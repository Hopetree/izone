from django import template

register = template.Library()


@register.filter
def status_badge_class(status):
    mapping = {
        'SUCCESS': 'console-badge-success',
        'FAILURE': 'console-badge-danger',
        'STARTED': 'console-badge-info',
        'RETRY': 'console-badge-warning',
        'REVOKED': 'console-badge-muted',
        'PENDING': 'console-badge-muted',
    }
    return mapping.get((status or '').upper(), 'console-badge-muted')
