(function () {
    'use strict';

    // ---- 自定义下拉选择框 ----
    function closeOtherSelects(current) {
        document.querySelectorAll('.cselect.open').forEach(function (other) {
            if (other === current) return;
            other.classList.remove('open');
            var trigger = other.querySelector('.cselect-trigger');
            if (trigger) trigger.setAttribute('aria-expanded', 'false');
        });
    }

    function enhanceSelect(select) {
        if (select.dataset.cselectReady === '1' || !select.options.length) return;
        select.dataset.cselectReady = '1';

        var options = Array.prototype.slice.call(select.options);
        var wrapper = document.createElement('div');
        wrapper.className = 'cselect';
        if (select.classList.contains('console-select-wide')) {
            wrapper.classList.add('cselect-wide');
        }

        var trigger = document.createElement('button');
        trigger.type = 'button';
        trigger.className = 'cselect-trigger';
        trigger.setAttribute('aria-haspopup', 'listbox');
        trigger.setAttribute('aria-expanded', 'false');

        var label = document.createElement('span');
        label.className = 'cselect-label';
        var arrow = document.createElement('span');
        arrow.className = 'cselect-arrow';
        arrow.innerHTML = '<i class="fa fa-angle-down"></i>';
        trigger.appendChild(label);
        trigger.appendChild(arrow);

        var menu = document.createElement('div');
        menu.className = 'cselect-menu';
        menu.setAttribute('role', 'listbox');

        var optionButtons = [];

        function sync() {
            var current = select.options[select.selectedIndex] || select.options[0];
            var text = current ? (current.textContent || '').trim() : '';
            label.textContent = text;
            trigger.title = text;
            optionButtons.forEach(function (item, i) {
                var selected = i === select.selectedIndex;
                item.classList.toggle('selected', selected);
                item.setAttribute('aria-selected', selected ? 'true' : 'false');
            });
        }

        function open() {
            closeOtherSelects(wrapper);
            wrapper.classList.add('open');
            trigger.setAttribute('aria-expanded', 'true');
            var selectedBtn = optionButtons[select.selectedIndex];
            if (selectedBtn) selectedBtn.scrollIntoView({block: 'nearest'});
        }

        function close() {
            wrapper.classList.remove('open');
            trigger.setAttribute('aria-expanded', 'false');
        }

        options.forEach(function (opt, index) {
            var item = document.createElement('button');
            item.type = 'button';
            item.className = 'cselect-option';
            item.setAttribute('role', 'option');
            var text = (opt.textContent || '').trim();
            item.textContent = text;
            item.title = text;
            item.dataset.value = opt.value;
            item.addEventListener('click', function () {
                select.selectedIndex = index;
                select.dispatchEvent(new Event('change', {bubbles: true}));
                sync();
                close();
                trigger.focus();
            });
            menu.appendChild(item);
            optionButtons.push(item);
        });

        trigger.addEventListener('click', function (e) {
            e.stopPropagation();
            if (wrapper.classList.contains('open')) close(); else open();
        });

        trigger.addEventListener('keydown', function (e) {
            if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
                e.preventDefault();
                if (!wrapper.classList.contains('open')) open();
                var selectedBtn = optionButtons[select.selectedIndex] || optionButtons[0];
                if (selectedBtn) selectedBtn.focus();
            }
        });

        wrapper.addEventListener('keydown', function (e) {
            if (e.key === 'Escape') {
                close();
                trigger.focus();
            } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
                var index = optionButtons.indexOf(document.activeElement);
                if (index !== -1) {
                    e.preventDefault();
                    var next = index + (e.key === 'ArrowDown' ? 1 : -1);
                    if (next >= 0 && next < optionButtons.length) optionButtons[next].focus();
                }
            }
        });

        document.addEventListener('click', function (e) {
            if (!wrapper.contains(e.target)) close();
        });

        select.addEventListener('change', sync);

        if (select.id) {
            var labelEl = document.querySelector('label[for="' + select.id + '"]');
            if (labelEl) {
                trigger.id = select.id + '-trigger';
                labelEl.setAttribute('for', trigger.id);
                trigger.setAttribute('aria-label', (labelEl.textContent || '').trim());
            }
        }

        select.parentNode.insertBefore(wrapper, select);
        wrapper.appendChild(select);
        wrapper.appendChild(trigger);
        wrapper.appendChild(menu);
        select.classList.add('console-select-enhanced');
        select.setAttribute('aria-hidden', 'true');
        select.tabIndex = -1;
        sync();
    }

    function initCustomSelects() {
        document.querySelectorAll('select.console-select').forEach(enhanceSelect);
    }

    // ---- 文章发布状态开关 ----
    function syncPublishSwitch(input) {
        var wrapper = input.closest('.console-switch');
        if (!wrapper) return;
        var label = wrapper.querySelector('.console-switch-label');
        if (!label) return;
        label.textContent = input.checked ? '已发布' : '草稿';
        label.classList.toggle('is-published', input.checked);
    }

    function initPublishSwitches() {
        var tokenInput = document.getElementById('console-csrf-token');
        document.querySelectorAll('.console-switch-input').forEach(function (input) {
            if (input.dataset.switchReady === '1') return;
            input.dataset.switchReady = '1';
            syncPublishSwitch(input);
            input.addEventListener('change', function () {
                var targetState = input.checked;
                var previousState = !targetState;
                var permissionDisabled = input.dataset.permissionDisabled === '1';
                input.disabled = true;
                fetch(input.dataset.url, {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json',
                        'X-CSRFToken': tokenInput ? tokenInput.value : ''
                    },
                    body: JSON.stringify({is_publish: targetState})
                }).then(function (resp) {
                    return resp.json().catch(function () {
                        return {success: false, error: '请求失败'};
                    }).then(function (data) {
                        return {ok: resp.ok, data: data};
                    });
                }).then(function (result) {
                    if (!result.ok || !result.data.success) {
                        input.checked = previousState;
                        syncPublishSwitch(input);
                        alert(result.data.error || '修改失败');
                    } else {
                        input.checked = !!result.data.is_publish;
                        syncPublishSwitch(input);
                    }
                }).catch(function () {
                    input.checked = previousState;
                    syncPublishSwitch(input);
                    alert('修改失败，请稍后重试');
                }).finally(function () {
                    input.disabled = permissionDisabled;
                });
            });
        });
    }

    function initConsole() {
        initCustomSelects();
        initPublishSwitches();
    }

    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', initConsole);
    } else {
        initConsole();
    }

    // ---- 总览图表（仅总览页加载了 echarts） ----
    if (typeof echarts === 'undefined') return;

    var theme = window.consoleChartTheme || {
        textColor: '#464646',
        axisColor: '#8a919f',
        splitColor: 'rgba(0,0,0,0.08)'
    };

    function loadData(id) {
        var el = document.getElementById(id);
        if (!el) return [];
        try {
            return JSON.parse(el.textContent);
        } catch (e) {
            return [];
        }
    }

    var charts = [];

    function initChart(domId, option) {
        var dom = document.getElementById(domId);
        if (!dom) return;
        var chart = echarts.init(dom);
        chart.setOption(option);
        charts.push(chart);
    }

    function baseAxisOptions() {
        return {
            axisLabel: {
                color: theme.axisColor,
                fontSize: 11
            },
            axisLine: {
                lineStyle: {color: theme.splitColor}
            },
            splitLine: {
                lineStyle: {color: theme.splitColor}
            }
        };
    }

    function baseLegendOptions() {
        return {
            textStyle: {
                color: theme.textColor,
                fontSize: 10
            }
        };
    }

    function baseTooltipOptions(trigger) {
        return {
            trigger: trigger || 'axis',
            axisPointer: {type: 'shadow'}
        };
    }

    // 两周有效访问量
    var dayViewsData = loadData('day-views-data');
    if (dayViewsData.length) {
        initChart('day-views-chart', {
            color: ['#3ba272', '#9a60b4', '#f38b53', '#fac858'],
            tooltip: baseTooltipOptions(),
            legend: Object.assign({
                data: ['本周访问量', '上周访问量', '今日预测', '上周此时']
            }, baseLegendOptions()),
            grid: {left: 40, right: 12, top: 36, bottom: 24},
            dataset: {
                source: [['product', '本周访问量', '上周访问量', '今日预测', '上周此时']].concat(dayViewsData)
            },
            xAxis: Object.assign({type: 'category'}, baseAxisOptions()),
            yAxis: Object.assign({type: 'value'}, baseAxisOptions()),
            series: [
                {type: 'line', label: {show: true, position: 'top', fontSize: 9, color: theme.textColor}},
                {type: 'line', label: {show: true, position: 'top', fontSize: 9, color: theme.textColor}},
                {type: 'line', label: {show: false}},
                {type: 'line', label: {show: false}}
            ]
        });
    }

    // 24 小时有效访问量
    var hoursViewsData = loadData('hours-views-data');
    if (hoursViewsData.length) {
        initChart('hours-views-chart', {
            color: ['#5470c6', '#91cc75', '#73c0de', '#fac858', '#fc8452', '#3ba272', '#ee6666', '#9a60b4'],
            tooltip: baseTooltipOptions(),
            legend: baseLegendOptions(),
            grid: {left: 40, right: 12, top: 36, bottom: 24},
            dataset: {
                source: [['product', '今日文章', '今日单页面', '昨日文章', '昨日单页面']].concat(hoursViewsData)
            },
            xAxis: Object.assign({type: 'category'}, baseAxisOptions()),
            yAxis: Object.assign({type: 'value'}, baseAxisOptions()),
            series: [
                {type: 'bar', stack: '今日'},
                {type: 'bar', stack: '今日'},
                {type: 'bar', stack: '昨日'},
                {type: 'bar', stack: '昨日'}
            ]
        });
    }

    // 30 天有效访问量
    var monthViewsData = loadData('month-views-data');
    if (monthViewsData.length) {
        initChart('month-views-chart', {
            color: ['#ee6666', '#fac858', '#fc8452', '#ea7ccc', '#9a60b4', '#5470c6', '#91cc75', '#73c0de', '#3ba272'],
            tooltip: baseTooltipOptions(),
            legend: Object.assign({data: ['每日访问量']}, baseLegendOptions()),
            grid: {left: 40, right: 12, top: 36, bottom: 24},
            dataset: {
                source: [['product', '每日访问量']].concat(monthViewsData)
            },
            xAxis: Object.assign({type: 'category'}, baseAxisOptions()),
            yAxis: Object.assign({type: 'value'}, baseAxisOptions()),
            series: [
                {type: 'line', label: {show: true, position: 'top', fontSize: 9, color: theme.textColor}}
            ]
        });
    }

    // 平台用户总数趋势
    var userGrowthData = loadData('user-growth-data');
    if (userGrowthData.length) {
        initChart('user-growth-chart', {
            color: ['#fc8452', '#ee6666', '#fac858', '#9a60b4', '#5470c6', '#91cc75', '#73c0de', '#3ba272'],
            tooltip: baseTooltipOptions(),
            legend: Object.assign({data: ['用户总数']}, baseLegendOptions()),
            grid: {left: 40, right: 12, top: 36, bottom: 24},
            dataset: {
                source: [['product', '用户总数']].concat(userGrowthData)
            },
            xAxis: Object.assign({type: 'category'}, baseAxisOptions()),
            yAxis: Object.assign({type: 'value'}, baseAxisOptions()),
            series: [
                {type: 'line', label: {show: true, position: 'top', fontSize: 9, color: theme.textColor}}
            ]
        });
    }

    window.addEventListener('resize', function () {
        charts.forEach(function (chart) {
            chart.resize();
        });
    });
})();
