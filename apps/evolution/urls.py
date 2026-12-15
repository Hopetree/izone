from django.urls import path

from .views import EvolutionListView, EvolutionDetailView

urlpatterns = [
    path('', EvolutionListView.as_view(), name='index'),
    path('<slug:slug>/', EvolutionDetailView.as_view(), name='detail'),
]
