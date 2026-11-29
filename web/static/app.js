(function () {
  var btn = document.getElementById('theme-toggle');
  if (btn) {
    btn.addEventListener('click', function () {
      var cur = document.documentElement.getAttribute('data-theme') === 'dark' ? 'dark' : 'light';
      var next = cur === 'dark' ? 'light' : 'dark';
      document.documentElement.setAttribute('data-theme', next);
      localStorage.setItem('jdex-theme', next);
    });
  }

  var form = document.getElementById('filter-form');
  var qInput = document.getElementById('q-input');
  var catInput = document.getElementById('cat-input');
  var marketInput = document.getElementById('market-input');
  var results = document.getElementById('results-region');
  if (!form || !qInput || !results) return;

  var timer = null;
  var controller = null;

  function fetchResults() {
    var params = new URLSearchParams();
    if (qInput.value.trim()) params.set('q', qInput.value.trim());
    if (catInput.value) params.set('category', catInput.value);
    if (marketInput.value) params.set('market', marketInput.value);

    var qs = params.toString();
    var pageUrl = qs ? '/?' + qs : '/';
    window.history.replaceState(null, '', pageUrl);

    if (controller) controller.abort();
    controller = new AbortController();

    fetch('/partials/parts' + (qs ? '?' + qs : ''), { signal: controller.signal })
      .then(function (r) { return r.ok ? r.text() : Promise.reject(r.status); })
      .then(function (html) { results.innerHTML = html; })
      .catch(function () {});
  }

  qInput.addEventListener('input', function () {
    clearTimeout(timer);
    timer = setTimeout(fetchResults, 140);
  });

  form.addEventListener('submit', function (e) {
    e.preventDefault();
    clearTimeout(timer);
    fetchResults();
  });

  document.querySelectorAll('.seg-btn[data-market]').forEach(function (b) {
    b.addEventListener('click', function () {
      marketInput.value = b.getAttribute('data-market') || '';
      document.querySelectorAll('.seg-btn[data-market]').forEach(function (x) {
        x.classList.toggle('is-active', x === b);
      });
      fetchResults();
    });
  });

  document.querySelectorAll('.cat-tile[data-category]').forEach(function (a) {
    a.addEventListener('click', function (e) {
      e.preventDefault();
      catInput.value = a.getAttribute('data-category') || '';
      document.querySelectorAll('.cat-tile[data-category]').forEach(function (x) {
        x.classList.toggle('is-active', x === a);
      });
      fetchResults();
    });
  });
})();
