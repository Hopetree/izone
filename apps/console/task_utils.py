import ast
import json


INTERVAL_PERIOD_CN = {
    'days': '天',
    'hours': '小时',
    'minutes': '分钟',
    'seconds': '秒',
    'microseconds': '微秒',
}


def _decode_bytes_repr(raw):
    """兼容 TaskResult 历史数据里的 b'...' 存储格式。"""
    if raw is None:
        return ''
    if isinstance(raw, bytes):
        return raw.decode('utf-8', errors='replace')
    text = str(raw)
    stripped = text.strip()
    if stripped.startswith(("b'", 'b"')):
        try:
            value = ast.literal_eval(stripped)
        except (ValueError, SyntaxError):
            return text
        if isinstance(value, bytes):
            return value.decode('utf-8', errors='replace')
        return str(value)
    return text


def _parse_once(text):
    stripped = text.strip()
    if not stripped:
        return text, False
    try:
        return json.loads(stripped), True
    except (ValueError, TypeError):
        pass
    try:
        return ast.literal_eval(stripped), True
    except (ValueError, SyntaxError):
        return text, False


def pretty_task_value(raw):
    """把 args/kwargs/result/meta 展示成可读文本，解析失败则原样返回。"""
    if raw is None:
        return ''
    text = _decode_bytes_repr(raw).strip()
    if not text:
        return ''
    value, ok = _parse_once(text)
    if not ok:
        return text
    for _ in range(3):
        if isinstance(value, bytes):
            value = value.decode('utf-8', errors='replace')
        if not isinstance(value, str):
            break
        value, ok = _parse_once(value)
        if not ok:
            break
    if isinstance(value, str):
        return value
    try:
        return json.dumps(value, indent=2, ensure_ascii=False, default=str)
    except (TypeError, ValueError):
        return str(value)


def format_duration(start, end):
    if not start or not end:
        return '-'
    seconds = (end - start).total_seconds()
    if seconds < 0:
        return '-'
    if seconds < 1:
        return '{} ms'.format(int(round(seconds * 1000)))
    if seconds < 60:
        return '{:.2f} s'.format(seconds)
    minutes, seconds = divmod(int(seconds), 60)
    if minutes < 60:
        return '{}分{}秒'.format(minutes, seconds)
    hours, minutes = divmod(minutes, 60)
    return '{}时{}分'.format(hours, minutes)


def describe_schedule(task):
    if task.interval_id and task.interval:
        period = INTERVAL_PERIOD_CN.get(task.interval.period, task.interval.period)
        return '每隔 {} {}'.format(task.interval.every, period)
    if task.crontab_id and task.crontab:
        crontab = task.crontab
        expr = '{} {} {} {} {}'.format(
            crontab.minute, crontab.hour, crontab.day_of_month,
            crontab.month_of_year, crontab.day_of_week
        )
        if crontab.timezone:
            return 'Cron: {} ({})'.format(expr, crontab.timezone)
        return 'Cron: {}'.format(expr)
    if task.solar_id and task.solar:
        return 'Solar: {}'.format(task.solar)
    if task.clocked_id and task.clocked:
        return 'Clocked: {}'.format(task.clocked.clocked_time)
    return '—'
