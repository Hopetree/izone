import json
from pathlib import Path
from urllib.parse import urlencode

from django.http import FileResponse, Http404
from django.urls import reverse
from django.views.generic import TemplateView, View

APP_DIR = Path(__file__).resolve().parent
CATALOG_PATH = APP_DIR / 'catalog.json'
ARTIFACTS_ROOT = (APP_DIR / 'artifacts').resolve()


def load_catalog():
    """读取仓库内的模型作品清单，返回 (按日期倒序的条目, 系列名称映射)。"""
    with CATALOG_PATH.open(encoding='utf-8') as f:
        data = json.load(f)
    series_map = data.get('series', {})
    items = []
    for raw in data.get('items', []):
        item = dict(raw)
        item['series_label'] = series_map.get(item.get('series', ''), item.get('series', ''))
        items.append(item)
    items.sort(key=lambda x: (x.get('date', ''), x.get('slug', '')), reverse=True)
    return items, series_map


def _filter_url(model='', series=''):
    params = {}
    if model:
        params['model'] = model
    if series:
        params['series'] = series
    base = reverse('evolution:index')
    query = urlencode(params)
    return f'{base}?{query}' if query else base


class EvolutionListView(TemplateView):
    template_name = 'evolution/list.html'

    def get_context_data(self, **kwargs):
        context = super().get_context_data(**kwargs)
        all_items, series_map = load_catalog()

        models = sorted({item['model'] for item in all_items if item.get('model')})
        series_values = sorted(
            {item['series'] for item in all_items if item.get('series')},
            key=lambda value: series_map.get(value, value),
        )

        selected_model = self.request.GET.get('model', '').strip()
        selected_series = self.request.GET.get('series', '').strip()
        if selected_model not in models:
            selected_model = ''
        if selected_series not in series_values:
            selected_series = ''

        items = [
            item for item in all_items
            if (not selected_model or item.get('model') == selected_model)
            and (not selected_series or item.get('series') == selected_series)
        ]

        model_options = [{
            'label': '全部',
            'url': _filter_url(series=selected_series),
            'active': not selected_model,
        }]
        model_options += [{
            'label': model,
            'url': _filter_url(model=model, series=selected_series),
            'active': model == selected_model,
        } for model in models]

        series_options = [{
            'label': '全部',
            'url': _filter_url(model=selected_model),
            'active': not selected_series,
        }]
        series_options += [{
            'label': series_map.get(series, series),
            'url': _filter_url(model=selected_model, series=series),
            'active': series == selected_series,
        } for series in series_values]

        context.update({
            'items': items,
            'total_count': len(all_items),
            'selected_model': selected_model,
            'selected_series': selected_series,
            'model_options': model_options,
            'series_options': series_options,
        })
        return context


class EvolutionDetailView(View):
    """按字节原样返回单文件 HTML，不经过 Django 模板渲染。"""

    def get(self, request, slug):
        items, _ = load_catalog()
        item = next((entry for entry in items if entry.get('slug') == slug), None)
        if not item or not item.get('file'):
            raise Http404('记录不存在')

        target = (ARTIFACTS_ROOT / item['file']).resolve()
        try:
            target.relative_to(ARTIFACTS_ROOT)
        except ValueError:
            raise Http404('记录不存在')
        if not target.is_file():
            raise Http404('记录不存在')

        response = FileResponse(target.open('rb'), content_type='text/html')
        response['Content-Type'] = 'text/html; charset=utf-8'
        response['Content-Disposition'] = 'inline'
        response['Content-Security-Policy'] = (
            'sandbox allow-scripts allow-forms allow-modals allow-popups allow-presentation'
        )
        response['X-Content-Type-Options'] = 'nosniff'
        response['Referrer-Policy'] = 'no-referrer'
        response['Cache-Control'] = 'no-cache'
        return response
