from django.http import Http404
from django.test import RequestFactory, SimpleTestCase

from evolution import views


class EvolutionCatalogTests(SimpleTestCase):

    def test_catalog_integrity(self):
        items, _ = views.load_catalog()
        self.assertTrue(items, 'catalog 不能为空')
        slugs = [item['slug'] for item in items]
        self.assertEqual(len(slugs), len(set(slugs)), 'slug 不能重复')
        for item in items:
            for field in ('slug', 'title', 'date', 'model', 'file'):
                self.assertTrue(item.get(field), f'{item.get("slug")} 缺少字段 {field}')
            target = (views.ARTIFACTS_ROOT / item['file']).resolve()
            target.relative_to(views.ARTIFACTS_ROOT)
            self.assertTrue(target.is_file(), f'文件不存在: {item["file"]}')
            if item.get('cover'):
                cover = views.APP_DIR / 'static' / item['cover']
                self.assertTrue(cover.is_file(), f'封面不存在: {item["cover"]}')
            event = item.get('event') or {}
            for field in ('date', 'title', 'description'):
                self.assertTrue(event.get(field), f'{item.get("slug")} 缺少 event.{field}')

    def test_detail_returns_raw_html_with_headers(self):
        items, _ = views.load_catalog()
        item = items[0]
        request = RequestFactory().get(f'/evolution/{item["slug"]}/')
        response = views.EvolutionDetailView.as_view()(request, slug=item['slug'])
        body = b''.join(response.streaming_content)
        expected = (views.ARTIFACTS_ROOT / item['file']).read_bytes()
        self.assertEqual(body, expected)
        self.assertEqual(response['Content-Type'], 'text/html; charset=utf-8')
        self.assertIn('sandbox allow-scripts', response['Content-Security-Policy'])
        self.assertNotIn('allow-same-origin', response['Content-Security-Policy'])
        self.assertEqual(response['X-Content-Type-Options'], 'nosniff')

    def test_detail_unknown_slug_returns_404(self):
        request = RequestFactory().get('/evolution/not-found/')
        with self.assertRaises(Http404):
            views.EvolutionDetailView.as_view()(request, slug='not-found')

    def test_list_filters_by_model_and_series(self):
        def context_for(query=''):
            view = views.EvolutionListView()
            view.request = RequestFactory().get('/evolution/' + query)
            view.kwargs = {}
            return view.get_context_data()

        all_context = context_for()
        self.assertGreaterEqual(len(all_context['items']), 2)
        self.assertEqual(len(all_context['model_options']), len({i['model'] for i in all_context['items']}) + 1)
        self.assertEqual(len(all_context['series_options']), len({i['series'] for i in all_context['items']}) + 1)
        dates = [item['date'] for item in all_context['items']]
        self.assertEqual(dates, sorted(dates, reverse=True))

        item = all_context['items'][0]
        same_model = context_for('?model=' + item['model'])
        self.assertTrue(all(i['model'] == item['model'] for i in same_model['items']))
        self.assertEqual(
            len(same_model['items']),
            len([i for i in all_context['items'] if i['model'] == item['model']]),
        )

        same_series = context_for('?series=' + item['series'])
        self.assertTrue(all(i['series'] == item['series'] for i in same_series['items']))
        self.assertEqual(
            len(same_series['items']),
            len([i for i in all_context['items'] if i['series'] == item['series']]),
        )

        unknown = context_for('?model=not-exist')
        self.assertEqual(unknown['selected_model'], '')
        self.assertEqual(len(unknown['items']), len(all_context['items']))
