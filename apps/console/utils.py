from functools import wraps

from django.contrib.auth.views import redirect_to_login
from django.core.paginator import Paginator, EmptyPage, PageNotAnInteger
from django.shortcuts import render, reverse


def staff_required(view_func):
    """管理台权限：未登录跳登录页，已登录非 staff 返回 403。"""
    @wraps(view_func)
    def _wrapped(request, *args, **kwargs):
        user = request.user
        if not user.is_authenticated:
            return redirect_to_login(request.get_full_path(), reverse('account_login'))
        if not (user.is_active and user.is_staff):
            return render(request, '403.html', status=403)
        return view_func(request, *args, **kwargs)

    return _wrapped


def paginate_queryset(request, queryset, per_page):
    paginator = Paginator(queryset, per_page)
    page_number = request.GET.get('page')
    try:
        page_obj = paginator.page(page_number)
    except PageNotAnInteger:
        page_obj = paginator.page(1)
    except EmptyPage:
        page_obj = paginator.page(paginator.num_pages)
    return paginator, page_obj


def render_paginated(request, queryset, template_name, per_page=20, context=None):
    paginator, page_obj = paginate_queryset(request, queryset, per_page)
    ctx = {
        'paginator': paginator,
        'page_obj': page_obj,
        'is_paginated': paginator.num_pages > 1,
        'object_list': page_obj.object_list,
    }
    if context:
        ctx.update(context)
    return render(request, template_name, ctx)
