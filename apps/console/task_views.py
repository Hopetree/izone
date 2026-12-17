import json
from datetime import timedelta

from celery import current_app
from django.http import JsonResponse
from django.shortcuts import get_object_or_404, render
from django.utils import timezone
from django.views.decorators.http import require_POST
from django_celery_beat.models import PeriodicTask
from django_celery_results.models import TaskResult

from .task_utils import describe_schedule, format_duration, pretty_task_value
from .utils import paginate_queryset, staff_required

COMMON_STATUSES = ['SUCCESS', 'FAILURE', 'STARTED', 'RETRY', 'PENDING', 'REVOKED']
TIME_RANGE_CHOICES = (
    ('today', '今天'),
    ('7d', '近 7 天'),
    ('30d', '近 30 天'),
)


def _periodic_task_map():
    """task 路径 → 定时任务名称列表（多个定时任务可以共用同一个 task）。"""
    mapping = {}
    for task in PeriodicTask.objects.all().order_by('id'):
        mapping.setdefault(task.task, []).append(task.name)
    return mapping


def _attach_result_extras(results, mapping):
    items = list(results)
    for result in items:
        result.periodic_task_names = mapping.get(result.task_name, [])
        result.duration_text = format_duration(result.date_created, result.date_done)
    return items


@staff_required
def task_list(request):
    tasks = list(PeriodicTask.objects.select_related(
        'interval', 'crontab', 'solar', 'clocked'
    ).order_by('-enabled', 'name'))

    stats_by_task = {}
    for task_path in {task.task for task in tasks}:
        result_qs = TaskResult.objects.filter(task_name=task_path)
        stats_by_task[task_path] = {
            'count': result_qs.count(),
            'latest': result_qs.order_by('-date_created').first(),
        }

    recent_since = timezone.now() - timedelta(hours=24)
    recent_results = TaskResult.objects.filter(date_created__gte=recent_since)
    summary = {
        'total': len(tasks),
        'enabled': sum(1 for task in tasks if task.enabled),
        'disabled': sum(1 for task in tasks if not task.enabled),
        'recent_success': recent_results.filter(status='SUCCESS').count(),
        'recent_failure': recent_results.filter(status='FAILURE').count(),
        'result_total': TaskResult.objects.count(),
    }

    for task in tasks:
        task.schedule_text = describe_schedule(task)
        task_info = stats_by_task.get(task.task, {})
        task.result_count = task_info.get('count', 0)
        task.latest_result = task_info.get('latest')
        task.args_pretty = pretty_task_value(task.args)
        task.kwargs_pretty = pretty_task_value(task.kwargs)

    return render(request, 'console/task_list.html', {
        'tasks': tasks,
        'summary': summary,
    })


@staff_required
def task_detail(request, pk):
    task = get_object_or_404(PeriodicTask.objects.select_related(
        'interval', 'crontab', 'solar', 'clocked'
    ), pk=pk)
    mapping = _periodic_task_map()
    result_queryset = TaskResult.objects.filter(task_name=task.task).order_by('-date_created')
    paginator, page_obj = paginate_queryset(request, result_queryset, 20)
    page_obj.object_list = _attach_result_extras(page_obj.object_list, mapping)

    return render(request, 'console/task_detail.html', {
        'task': task,
        'schedule_text': describe_schedule(task),
        'args_pretty': pretty_task_value(task.args),
        'kwargs_pretty': pretty_task_value(task.kwargs),
        'related_task_names': mapping.get(task.task, []),
        'task_result_count': result_queryset.count(),
        'paginator': paginator,
        'page_obj': page_obj,
        'is_paginated': paginator.num_pages > 1,
    })


@staff_required
def task_result_list(request):
    mapping = _periodic_task_map()
    queryset = TaskResult.objects.all()

    selected_task = request.GET.get('task', '').strip()
    if selected_task:
        queryset = queryset.filter(task_name=selected_task)

    selected_status = request.GET.get('status', '').strip()
    if selected_status:
        queryset = queryset.filter(status=selected_status)

    selected_period = request.GET.get('period', '').strip()
    now = timezone.now()
    if selected_period == 'today':
        queryset = queryset.filter(date_created__date=now.date())
    elif selected_period == '7d':
        queryset = queryset.filter(date_created__gte=now - timedelta(days=7))
    elif selected_period == '30d':
        queryset = queryset.filter(date_created__gte=now - timedelta(days=30))

    keyword = request.GET.get('q', '').strip()
    if keyword:
        queryset = queryset.filter(task_id__icontains=keyword)

    queryset = queryset.order_by('-date_created')
    paginator, page_obj = paginate_queryset(request, queryset, 30)
    page_obj.object_list = _attach_result_extras(page_obj.object_list, mapping)

    task_options = []
    seen_tasks = set()
    for task in PeriodicTask.objects.all().order_by('id'):
        if task.task in seen_tasks:
            continue
        names = mapping.get(task.task, [])
        if names:
            label = '{} · {}'.format(' / '.join(names), task.task)
        else:
            label = task.task
        task_options.append({'value': task.task, 'label': label})
        seen_tasks.add(task.task)
    for task_name in TaskResult.objects.values_list('task_name', flat=True).distinct():
        if task_name and task_name not in seen_tasks:
            task_options.append({
                'value': task_name,
                'label': '{}（未关联定时任务）'.format(task_name),
            })
            seen_tasks.add(task_name)

    status_options = sorted(set(TaskResult.objects.values_list('status', flat=True).distinct()) |
                            set(COMMON_STATUSES))

    return render(request, 'console/task_result_list.html', {
        'paginator': paginator,
        'page_obj': page_obj,
        'is_paginated': paginator.num_pages > 1,
        'task_options': task_options,
        'status_options': status_options,
        'time_range_choices': TIME_RANGE_CHOICES,
        'selected_task': selected_task,
        'selected_status': selected_status,
        'selected_period': selected_period,
        'q': keyword,
    })


@staff_required
def task_result_detail(request, pk):
    result = get_object_or_404(TaskResult, pk=pk)
    mapping = _periodic_task_map()
    return render(request, 'console/task_result_detail.html', {
        'result': result,
        'periodic_task_names': mapping.get(result.task_name, []),
        'duration_text': format_duration(result.date_created, result.date_done),
        'task_args_pretty': pretty_task_value(result.task_args),
        'task_kwargs_pretty': pretty_task_value(result.task_kwargs),
        'result_pretty': pretty_task_value(result.result),
        'meta_pretty': pretty_task_value(result.meta),
        'traceback_text': result.traceback or '',
    })


@staff_required
def task_run(request):
    tasks = list(PeriodicTask.objects.all().order_by('-enabled', 'name'))
    return render(request, 'console/task_run.html', {'tasks': tasks})


@staff_required
@require_POST
def task_execute(request):
    task_name = (request.POST.get('task_name') or '').strip()
    args_text = request.POST.get('args', '[]')
    kwargs_text = request.POST.get('kwargs', '{}')

    if not task_name:
        return JsonResponse({'error': '请选择要执行的任务'}, status=400)

    try:
        args = json.loads(args_text)
        kwargs = json.loads(kwargs_text)
    except (TypeError, ValueError):
        return JsonResponse({'error': 'args / kwargs 不是合法的 JSON 格式'}, status=400)

    if not isinstance(args, list) or not isinstance(kwargs, dict):
        return JsonResponse({'error': 'args 必须是 JSON 数组，kwargs 必须是 JSON 对象'}, status=400)

    try:
        result = current_app.send_task(task_name, args=args, kwargs=kwargs)
    except Exception as exc:
        return JsonResponse({'error': '任务提交失败：{}'.format(exc)}, status=500)

    return JsonResponse({
        'message': 'Task executed',
        'task_id': result.id,
        'task_status': result.status,
    })
