import html as html_lib
import json
import re
import markdown
from django.db.models import Count, Q
from django.http import JsonResponse
from django.shortcuts import get_object_or_404, render
from django.views.decorators.http import require_POST
from django_celery_beat.models import PeriodicTask

from blog.models import Article, Category, Note
from .utils import paginate_queryset, render_paginated, staff_required


@staff_required
def index(request):
    article_qs = Article.objects.all()
    note_qs = Note.objects.all()
    task_qs = PeriodicTask.objects.all()
    stats = {
        'article_total': article_qs.count(),
        'article_published': article_qs.filter(is_publish=True).count(),
        'article_draft': article_qs.filter(is_publish=False).count(),
        'note_total': note_qs.count(),
        'note_draft': note_qs.filter(is_publish=False).count(),
        'task_total': task_qs.count(),
        'task_enabled': task_qs.filter(enabled=True).count(),
        'task_disabled': task_qs.filter(enabled=False).count(),
    }
    return render(request, 'console/index.html', {'stats': stats})


@staff_required
def article_list(request):
    queryset = Article.objects.select_related(
        'author', 'category', 'topic__subject'
    ).prefetch_related('tags').annotate(
        comment_num=Count('article_comments')
    ).order_by('-create_date')

    current_status = request.GET.get('status', '').strip()
    if current_status == 'published':
        queryset = queryset.filter(is_publish=True)
    elif current_status == 'draft':
        queryset = queryset.filter(is_publish=False)

    current_category = request.GET.get('category', '').strip()
    if current_category:
        queryset = queryset.filter(category__slug=current_category)

    keyword = request.GET.get('q', '').strip()
    if keyword:
        queryset = queryset.filter(
            Q(title__icontains=keyword) |
            Q(slug__icontains=keyword) |
            Q(author__username__icontains=keyword) |
            Q(topic__name__icontains=keyword)
        )

    context = {
        'categories': Category.objects.all().order_by('name'),
        'current_status': current_status,
        'current_category': current_category,
        'q': keyword,
    }
    return render_paginated(request, queryset, 'console/article_list.html',
                            per_page=20, context=context)


@staff_required
@require_POST
def article_toggle_publish(request, pk):
    article = get_object_or_404(Article, pk=pk)
    if not request.user.is_superuser and article.author != request.user:
        return JsonResponse({'success': False, 'error': '无权限修改该文章的发布状态'}, status=403)
    try:
        payload = json.loads(request.body or '{}')
    except (TypeError, ValueError):
        return JsonResponse({'success': False, 'error': '参数格式错误'}, status=400)
    is_publish = payload.get('is_publish')
    if not isinstance(is_publish, bool):
        return JsonResponse({'success': False, 'error': 'is_publish 必须是布尔值'}, status=400)
    if article.is_publish != is_publish:
        article.is_publish = is_publish
        article.save()
    return JsonResponse({'success': True, 'id': article.pk, 'is_publish': article.is_publish})


@staff_required
def note_list(request):
    queryset = Note.objects.all().order_by('-update_date')

    current_status = request.GET.get('status', '').strip()
    if current_status == 'published':
        queryset = queryset.filter(is_publish=True)
    elif current_status == 'draft':
        queryset = queryset.filter(is_publish=False)

    keyword = request.GET.get('q', '').strip()
    if keyword:
        queryset = queryset.filter(
            Q(title__icontains=keyword) |
            Q(tags__icontains=keyword) |
            Q(content__icontains=keyword)
        )

    paginator, page_obj = paginate_queryset(request, queryset, 20)
    page_obj.object_list = list(page_obj.object_list)
    md = markdown.Markdown(extensions=['markdown.extensions.extra', 'markdown.extensions.nl2br'])
    for note in page_obj.object_list:
        note.content_html = md.reset().convert(note.content or '')
        plain = re.sub(r'<[^>]+>', ' ', note.content_html)
        note.content_plain = re.sub(r'\s+', ' ', html_lib.unescape(plain)).strip()
    return render(request, 'console/note_list.html', {
        'paginator': paginator,
        'page_obj': page_obj,
        'is_paginated': paginator.num_pages > 1,
        'object_list': page_obj.object_list,
        'current_status': current_status,
        'q': keyword,
    })


@staff_required
@require_POST
def note_create(request):
    title = (request.POST.get('title') or '').strip()
    if not title:
        return JsonResponse({'success': False, 'error': '标题不能为空'}, status=400)
    if len(title) > 200:
        return JsonResponse({'success': False, 'error': '标题不能超过 200 个字符'}, status=400)
    tags_raw = request.POST.get('tags') or ''
    tags = ','.join(tag.strip() for tag in tags_raw.split(',') if tag.strip())
    if len(tags) > 200:
        return JsonResponse({'success': False, 'error': '标签总长度不能超过 200 个字符'}, status=400)
    content = request.POST.get('content') or ''
    is_publish = request.POST.get('is_publish') in ('1', 'true', 'on')
    note = Note.objects.create(title=title, content=content, tags=tags, is_publish=is_publish)
    return JsonResponse({'success': True, 'id': note.pk, 'title': note.title})
