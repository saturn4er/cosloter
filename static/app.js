(function () {
  function timeOnly(d) {
    return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  }
  function dayShort(d) {
    return d.toLocaleDateString([], { weekday: 'short', day: '2-digit', month: '2-digit' });
  }

  var grid = document.getElementById('grid');
  if (!grid) return;
  var durMin = parseInt(grid.dataset.durationMin || '60', 10);

  function startDate(unix) { return new Date(unix * 1000); }
  function endDate(unix) { return new Date((unix + durMin * 60) * 1000); }
  // "Sat 01.06 18:00-22:00"
  function rangeFull(unix) {
    var s = startDate(unix);
    return dayShort(s) + ' ' + timeOnly(s) + '-' + timeOnly(endDate(unix));
  }
  // "18:00-22:00"
  function rangeTime(unix) {
    return timeOnly(startDate(unix)) + '-' + timeOnly(endDate(unix));
  }

  // Localize day headers and start-time labels into the visitor's timezone.
  document.querySelectorAll('.day-header').forEach(function (h) {
    h.textContent = dayShort(startDate(parseInt(h.dataset.utc, 10)));
  });
  document.querySelectorAll('.hour-label').forEach(function (l) {
    l.textContent = timeOnly(startDate(parseInt(l.dataset.utc, 10)));
  });
  document.querySelectorAll('.best-slot').forEach(function (b) {
    b.textContent = rangeFull(parseInt(b.dataset.utc, 10)) + '; ';
  });

  var cells = Array.prototype.slice.call(grid.querySelectorAll('.cell'));

  // Heatmap: opacity by availability ratio; full overlap gets the 'all' class.
  cells.forEach(function (c) {
    var count = parseInt(c.dataset.count || '0', 10);
    var total = parseInt(c.dataset.total || '0', 10);
    if (total > 0) {
      c.style.setProperty('--fill', (count / total).toFixed(3));
      if (count === total && count > 0) c.classList.add('all');
    }
    c.title = rangeTime(parseInt(c.dataset.utc, 10)) + ' - free: ' + count + '/' + total;
  });

  var form = document.getElementById('availability-form');
  if (!form) return; // read-only view (no editing)

  // Pre-select this viewer's saved start times.
  cells.forEach(function (c) { if (c.classList.contains('mine')) c.classList.add('sel'); });

  var dragging = false, addMode = true;
  function setSel(c, on) { c.classList.toggle('sel', on); }

  grid.addEventListener('mousedown', function (e) {
    var c = e.target.closest('.cell'); if (!c) return;
    dragging = true; addMode = !c.classList.contains('sel');
    setSel(c, addMode); e.preventDefault();
  });
  grid.addEventListener('mouseover', function (e) {
    if (!dragging) return;
    var c = e.target.closest('.cell'); if (!c) return;
    setSel(c, addMode);
  });
  document.addEventListener('mouseup', function () { dragging = false; });

  // On submit, materialize selected cells as hidden "slot" inputs.
  form.addEventListener('submit', function () {
    form.querySelectorAll('input[name="slot"]').forEach(function (i) { i.remove(); });
    grid.querySelectorAll('.cell.sel').forEach(function (c) {
      var inp = document.createElement('input');
      inp.type = 'hidden'; inp.name = 'slot'; inp.value = c.dataset.utc;
      form.appendChild(inp);
    });
  });
})();
