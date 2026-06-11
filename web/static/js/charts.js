(function () {
  const dataEl = document.getElementById('stats-data');
  if (!dataEl) return;

  let data;
  try {
    data = JSON.parse(dataEl.textContent);
  } catch (e) {
    return;
  }

  const SVG_NS = 'http://www.w3.org/2000/svg';
  const PAD_BOTTOM = 28;
  const PAD_TOP = 16;
  const PAD_LEFT = 34;
  const PAD_RIGHT = 8;

  function clear(el) {
    while (el.firstChild) el.removeChild(el.firstChild);
  }

  function niceMax(value) {
    if (value <= 0) return 60;
    const magnitude = Math.pow(10, Math.floor(Math.log10(value)));
    const residual = value / magnitude;
    let niceResidual;
    if (residual <= 1) niceResidual = 1;
    else if (residual <= 2) niceResidual = 2;
    else if (residual <= 5) niceResidual = 5;
    else niceResidual = 10;
    return niceResidual * magnitude;
  }

  function formatGridLabel(minutes) {
    const m = Math.round(minutes);
    if (m > 0 && m % 60 === 0) {
      return (m / 60) + '時間';
    }
    return m + '分';
  }

  function buildAriaLabel(item) {
    const parts = (item.categories || [])
      .filter((c) => c.minutes > 0)
      .map((c) => c.name + ' ' + c.minutes + '分');
    const detail = parts.length ? parts.join('、') : '記録なし';
    return item.label + ' 合計 ' + item.total + '分（' + detail + '）';
  }

  function renderEmpty(svg, width, height, message) {
    const text = document.createElementNS(SVG_NS, 'text');
    text.setAttribute('x', String(width / 2));
    text.setAttribute('y', String(height / 2));
    text.setAttribute('text-anchor', 'middle');
    text.setAttribute('dominant-baseline', 'middle');
    text.setAttribute('class', 'chart-axis-label');
    text.textContent = message;
    svg.appendChild(text);
  }

  function drawGrid(svg, width, height, axisMax) {
    const plotHeight = height - PAD_BOTTOM - PAD_TOP;
    const levels = [0, axisMax / 2, axisMax];

    levels.forEach((level) => {
      const y = (height - PAD_BOTTOM) - (level / axisMax) * plotHeight;

      const line = document.createElementNS(SVG_NS, 'line');
      line.setAttribute('x1', String(PAD_LEFT));
      line.setAttribute('x2', String(width - PAD_RIGHT));
      line.setAttribute('y1', String(y));
      line.setAttribute('y2', String(y));
      line.setAttribute('class', 'chart-grid-line');
      svg.appendChild(line);

      const label = document.createElementNS(SVG_NS, 'text');
      label.setAttribute('x', String(PAD_LEFT - 6));
      label.setAttribute('y', String(y));
      label.setAttribute('text-anchor', 'end');
      label.setAttribute('dominant-baseline', 'middle');
      label.setAttribute('class', 'chart-grid-label');
      label.textContent = formatGridLabel(level);
      svg.appendChild(label);
    });
  }

  function buildTooltipContent(item) {
    const frag = document.createDocumentFragment();

    const title = document.createElement('div');
    title.className = 'chart-tooltip-title';
    title.textContent = item.label;
    frag.appendChild(title);

    const cats = (item.categories || []).filter((c) => c.minutes > 0);
    if (cats.length === 0) {
      const row = document.createElement('div');
      row.className = 'chart-tooltip-row';
      row.textContent = '記録なし';
      frag.appendChild(row);
    } else {
      cats.forEach((c) => {
        const row = document.createElement('div');
        row.className = 'chart-tooltip-row';

        const dot = document.createElement('span');
        dot.className = 'dot';
        dot.style.background = c.color;

        const name = document.createElement('span');
        name.className = 'name';
        name.textContent = c.name;

        const value = document.createElement('span');
        value.className = 'value';
        value.textContent = c.minutes + '分';

        row.appendChild(dot);
        row.appendChild(name);
        row.appendChild(value);
        frag.appendChild(row);
      });
    }

    const total = document.createElement('div');
    total.className = 'chart-tooltip-total';
    total.textContent = '合計 ' + item.total + '分';
    frag.appendChild(total);

    return frag;
  }

  function ensureTooltip(chart) {
    if (!chart.tooltip) {
      const tooltip = document.createElement('div');
      tooltip.className = 'chart-tooltip';
      tooltip.setAttribute('role', 'status');
      chart.panel.appendChild(tooltip);
      chart.tooltip = tooltip;
    }
    return chart.tooltip;
  }

  function hideTooltip(chart) {
    if (chart.tooltip) {
      chart.tooltip.classList.remove('is-visible');
    }
    if (chart.activeGroup) {
      chart.activeGroup.classList.remove('is-active');
      chart.activeGroup = null;
    }
  }

  function showTooltip(chart, item, group) {
    if (chart.activeGroup === group) {
      hideTooltip(chart);
      return;
    }
    hideTooltip(chart);

    const tooltip = ensureTooltip(chart);
    clear(tooltip);
    tooltip.appendChild(buildTooltipContent(item));
    tooltip.classList.add('is-visible');

    const panelRect = chart.panel.getBoundingClientRect();
    const groupRect = group.getBoundingClientRect();
    const tooltipRect = tooltip.getBoundingClientRect();

    let left = groupRect.left - panelRect.left + groupRect.width / 2 - tooltipRect.width / 2;
    left = Math.max(4, Math.min(left, panelRect.width - tooltipRect.width - 4));

    let top = groupRect.top - panelRect.top - tooltipRect.height - 8;
    if (top < 0) {
      top = groupRect.bottom - panelRect.top + 8;
    }

    tooltip.style.left = left + 'px';
    tooltip.style.top = top + 'px';

    chart.activeGroup = group;
    group.classList.add('is-active');
  }

  function renderChart(chart) {
    const { svg, series } = chart;
    if (!svg) return;

    clear(svg);
    hideTooltip(chart);

    const width = svg.clientWidth;
    const height = svg.clientHeight;
    if (width <= 0 || height <= 0) return;

    svg.setAttribute('viewBox', '0 0 ' + width + ' ' + height);

    if (!series || series.length === 0) {
      renderEmpty(svg, width, height, '記録がありません');
      return;
    }

    const maxTotal = series.reduce((m, s) => Math.max(m, s.total), 0);
    if (maxTotal <= 0) {
      renderEmpty(svg, width, height, '記録がありません');
      return;
    }

    const plotWidth = width - PAD_LEFT - PAD_RIGHT;
    const plotHeight = height - PAD_BOTTOM - PAD_TOP;
    const axisMax = niceMax(maxTotal);
    const scale = plotHeight / axisMax;

    drawGrid(svg, width, height, axisMax);

    const n = series.length;
    const slot = plotWidth / n;
    const barWidth = Math.max(slot * 0.55, 2);
    const labelStep = Math.max(1, Math.ceil(n / Math.max(1, Math.floor(plotWidth / 60))));

    series.forEach((item, i) => {
      const slotX = PAD_LEFT + i * slot;
      const x = slotX + (slot - barWidth) / 2;
      let yOffset = height - PAD_BOTTOM;

      const group = document.createElementNS(SVG_NS, 'g');
      group.setAttribute('class', 'chart-bar-group');
      group.setAttribute('tabindex', '0');
      group.setAttribute('role', 'button');
      group.setAttribute('aria-label', buildAriaLabel(item));

      (item.categories || []).forEach((cat) => {
        if (cat.minutes <= 0) return;
        const h = cat.minutes * scale;
        const rect = document.createElementNS(SVG_NS, 'rect');
        rect.setAttribute('x', String(x));
        rect.setAttribute('y', String(yOffset - h));
        rect.setAttribute('width', String(barWidth));
        rect.setAttribute('height', String(h));
        rect.setAttribute('fill', cat.color);
        rect.setAttribute('rx', '2');
        rect.setAttribute('class', 'chart-bar');
        group.appendChild(rect);
        yOffset -= h;
      });

      const hit = document.createElementNS(SVG_NS, 'rect');
      hit.setAttribute('x', String(slotX));
      hit.setAttribute('y', String(PAD_TOP));
      hit.setAttribute('width', String(slot));
      hit.setAttribute('height', String(plotHeight));
      hit.setAttribute('class', 'chart-hit');
      group.appendChild(hit);

      group.addEventListener('click', () => showTooltip(chart, item, group));
      group.addEventListener('keydown', (e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault();
          showTooltip(chart, item, group);
        }
      });

      svg.appendChild(group);

      if (i % labelStep === 0 || i === n - 1) {
        const label = document.createElementNS(SVG_NS, 'text');
        label.setAttribute('x', String(x + barWidth / 2));
        label.setAttribute('y', String(height - 8));
        label.setAttribute('text-anchor', 'middle');
        label.setAttribute('class', 'chart-axis-label');
        label.textContent = item.label;
        svg.appendChild(label);
      }
    });
  }

  const charts = [
    { svg: document.getElementById('chart-daily'), series: data.daily },
    { svg: document.getElementById('chart-weekly'), series: data.weekly },
    { svg: document.getElementById('chart-monthly'), series: data.monthly },
  ]
    .filter((chart) => chart.svg)
    .map((chart) => Object.assign(chart, {
      panel: chart.svg.parentElement,
      tooltip: null,
      activeGroup: null,
    }));

  const chartsByTarget = {};
  charts.forEach((chart) => {
    chartsByTarget[chart.svg.id.replace(/^chart-/, '')] = chart;
  });

  charts.forEach(renderChart);

  if (typeof ResizeObserver !== 'undefined') {
    charts.forEach((chart) => {
      const observer = new ResizeObserver(() => renderChart(chart));
      observer.observe(chart.svg);
    });
  } else {
    window.addEventListener('resize', () => charts.forEach(renderChart));
  }

  document.addEventListener('click', (e) => {
    charts.forEach((chart) => {
      if (chart.activeGroup && !chart.panel.contains(e.target)) {
        hideTooltip(chart);
      }
    });
  });

  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') {
      charts.forEach(hideTooltip);
    }
  });

  const tabs = Array.from(document.querySelectorAll('.tab'));

  function activateTab(tab) {
    tabs.forEach((t) => {
      const selected = t === tab;
      t.setAttribute('aria-selected', String(selected));
      t.setAttribute('tabindex', selected ? '0' : '-1');
    });

    document.querySelectorAll('.chart-panel').forEach((p) => p.classList.remove('is-active'));
    const panel = document.getElementById('panel-' + tab.dataset.target);
    if (panel) panel.classList.add('is-active');

    const chart = chartsByTarget[tab.dataset.target];
    if (chart) renderChart(chart);
  }

  tabs.forEach((tab, i) => {
    tab.addEventListener('click', () => activateTab(tab));
    tab.addEventListener('keydown', (e) => {
      let idx;
      switch (e.key) {
        case 'ArrowRight':
        case 'ArrowDown':
          idx = (i + 1) % tabs.length;
          break;
        case 'ArrowLeft':
        case 'ArrowUp':
          idx = (i - 1 + tabs.length) % tabs.length;
          break;
        case 'Home':
          idx = 0;
          break;
        case 'End':
          idx = tabs.length - 1;
          break;
        default:
          return;
      }
      e.preventDefault();
      tabs[idx].focus();
      activateTab(tabs[idx]);
    });
  });
})();
