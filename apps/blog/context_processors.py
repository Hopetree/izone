# -*- coding: utf-8 -*-
import datetime
import json
from django.conf import settings
from django.core.cache import cache
from .utils import (site_full_url, get_site_create_day)
from blog.models import SiteConfig

SITE_CONFIG_CACHE_KEY = 'blog:site_config_data'
SITE_CONFIG_CACHE_TTL = 3600


def get_site_config_data():
    """站点配置 JSON（带缓存；SiteConfig.save 时会清掉此缓存）"""
    config_data = cache.get(SITE_CONFIG_CACHE_KEY)
    if config_data is not None:
        return config_data
    site_config = SiteConfig.objects.first()
    config_data = json.loads(site_config.config_data) if site_config else {}
    cache.set(SITE_CONFIG_CACHE_KEY, config_data, SITE_CONFIG_CACHE_TTL)
    return config_data


# 静态文件版本（只收集常改的，不常改的直接在页面改），每次更新了静态文件就更新一下这个版本
# todo 可以做成自动化，每次拉git代码的时候检查是否更新了某个静态文件，自动更新版本
STATIC_VERSION = {
    'css_blog_base': '20240305.02',
    'css_blog_detail': '20261016.01',
    'css_blog_night': '20261213.01',

    'js_blog_base': '20240305.01',
    'js_blog_article': '20261217.01',
    'js_blog_code': '20240129.02',

    'css_tool_tool': '20241009.01',
    'js_tool_tool': '20241030.01',

    'css_portinfo_index': '20261213.01',
    'css_evolution_index': '20261215.04',

    'css_console': '20261217.06',
    'js_console': '20261217.03',
}


# 自定义上下文管理器
def settings_info(request):
    """
    上下文的属性值优先从网站配置模型读取，然后是环境变量，最后是默认值
    @param request:
    @return:
    """
    # 站点配置从缓存取，避免每个请求都查一次数据库
    config_data = get_site_config_data()

    site_create_date = config_data.get('site_create_date', settings.SITE_CREATE_DATE)
    site_create_date_info = get_site_create_day(site_create_date)
    return {
        'this_year': datetime.datetime.now().year,
        'site_create_date': site_create_date_info[0],
        'site_create_year': site_create_date_info[1],

        'site_logo_name': config_data.get('site_logo_name', settings.SITE_LOGO_NAME),
        'site_base_title': config_data.get('site_base_title', "一个使用Django搭建的网站"),
        'site_end_title': config_data.get('site_end_title', settings.SITE_END_TITLE),
        'site_description': config_data.get('site_description', settings.SITE_DESCRIPTION),
        'site_keywords': config_data.get('site_keywords', settings.SITE_KEYWORDS),
        'cnzz_protocol': config_data.get('site_cnzz_protocol', settings.CNZZ_PROTOCOL),
        '51la': config_data.get('site_la51_protocol', settings.LA51_PROTOCOL),
        'beian': config_data.get('site_icp_number', settings.BEIAN),
        'my_github': config_data.get('site_github', settings.MY_GITHUB),
        'site_verification': config_data.get('site_verification', settings.MY_SITE_VERIFICATION),
        'reward_wx': config_data.get('site_reward_wx', settings.REWARD_WX),
        'reward_zfb': config_data.get('site_reward_zfb', settings.REWARD_ZFB),
        'show_register': config_data.get('site_show_register', True),

        'site_url': site_full_url(),
        'static_version': STATIC_VERSION,
        'tool_flag': settings.TOOL_FLAG,
        'api_flag': settings.API_FLAG,
    }
