from django.urls import path

from . import views, task_views

app_name = 'console'

urlpatterns = [
    path('', views.index, name='index'),
    path('articles/', views.article_list, name='article_list'),
    path('articles/<int:pk>/toggle-publish/', views.article_toggle_publish, name='article_toggle_publish'),
    path('notes/', views.note_list, name='note_list'),
    path('notes/create/', views.note_create, name='note_create'),
    path('tasks/', task_views.task_list, name='task_list'),
    path('tasks/run/', task_views.task_run, name='task_run'),
    path('tasks/run/execute/', task_views.task_execute, name='task_execute'),
    path('tasks/results/', task_views.task_result_list, name='task_result_list'),
    path('tasks/results/<int:pk>/', task_views.task_result_detail, name='task_result_detail'),
    path('tasks/<int:pk>/', task_views.task_detail, name='task_detail'),
]
