/* Halaman Analisis: satu filter untuk tiga card (Ranking, Analisis LCS, Tabel DP).
   Satu kali submit mengisi ketiganya; pindah card tidak menghitung ulang.
   Pill yang meluncur di antara card memakai motion yang sama dengan menu atas (nav.js). */
(function () {
  "use strict";
  var $ = function (id) { return document.getElementById(id); };
  var tabList = $("view-tabs");
  var tabs = Array.prototype.slice.call(tabList.querySelectorAll('[role="tab"]'));

  function select(name) {
    tabs.forEach(function (t) {
      var on = t.dataset.view === name;
      t.setAttribute("aria-selected", String(on));
      t.tabIndex = on ? 0 : -1;
      $("view-" + t.dataset.view).classList.toggle("hidden", !on);
    });
  }
  function viewFromHash() {
    var name = location.hash.slice(1);
    return tabs.some(function (t) { return t.dataset.view === name; }) ? name : null;
  }
  function open(name) {
    select(name);
    history.replaceState(null, "", location.pathname + location.search + "#" + name);
    tabList.dispatchEvent(new Event("slider:sync"));
  }

  tabs.forEach(function (t, i) {
    t.addEventListener("click", function () { open(t.dataset.view); });
    t.addEventListener("keydown", function (ev) {
      var to = { ArrowRight: i + 1, ArrowLeft: i - 1, Home: 0, End: tabs.length - 1 }[ev.key];
      if (to === undefined) return;
      ev.preventDefault();
      var next = tabs[(to + tabs.length) % tabs.length];
      open(next.dataset.view);
      next.focus();
    });
  });

  // "Show Result": berapa pemain yang tampil, dan alasannya bila kurang dari yang diminta.
  function renderResultBar(p, savedAt) {
    var detail;
    if (p.mode === "sample" && p.sample_size > p.size) {
      detail = "Diminta " + App.fmtInt(p.sample_size) + ", tetapi data yang cocok hanya " + App.fmtInt(p.size) + ", jadi semuanya ditampilkan.";
    } else if (p.size < p.filtered_size) {
      detail = "Sampel dari " + App.fmtInt(p.filtered_size) + " pemain yang cocok dengan filter.";
    } else {
      detail = "Semua pemain yang cocok dengan filter.";
    }
    $("result-bar").innerHTML = '<span class="badge badge-lcs">Show Result</span> <b>' + App.fmtInt(p.size) + " pemain</b> " +
      '<span class="muted">' + App.esc(detail) + "</span>" +
      (savedAt ? ' <span class="badge badge-neutral">Hasil tersimpan · ' + App.esc(new Date(savedAt).toLocaleString("id-ID")) + "</span>" : "");
  }

  /** Isi ketiga card. savedAt diisi bila hasil diambil dari penyimpanan browser. */
  function show(d, dp, savedAt) {
    renderResultBar(d.population, savedAt);
    App.views.ranking(d);
    App.views.lcs(d);
    App.views.dp(dp, d.lcs_length);
    $("count-ranking").textContent = App.fmtInt(d.population_size);
    $("count-lcs").textContent = App.fmtInt(d.lcs_length);
    $("count-dp").textContent = dp.x.length + "×" + dp.y.length;
    $("results").classList.remove("hidden");
    open(firstView || "ranking");
    firstView = null;
    tabList.dispatchEvent(new Event("slider:refresh")); // lebar card baru bisa diukur setelah tampil
  }

  // Hasil analisis terakhir disimpan utuh di browser (localStorage), sehingga tombol
  // "Buka Analisis" di Dashboard bisa menampilkannya lagi tanpa memfilter dan menghitung ulang.
  // Bila hasilnya terlalu besar untuk kuota browser, yang disimpan hanya filternya;
  // karena sampling memakai seed, menjalankan ulang filter itu memberi populasi yang sama.
  function save(d, dp, query) {
    var summary = {
      criteria: d.population.criteria, size: d.population_size, lcs: d.lcs_length,
      similarity: d.similarity_percent, at: Date.now(), query: query
    };
    var full = Object.assign({ data: { compare: d, dp: dp } }, summary);
    if (!App.store.set("lastRun", full)) App.store.set("lastRun", summary);
  }

  // Link seperti /analisis?...#dp membuka card tersebut; filter berikutnya selalu mulai dari Ranking.
  var firstView = viewFromHash();

  var form = new App.PopulationForm($("population-form"));
  var run = form.onSubmit(async function (cfg) {
    var res;
    try {
      res = await Promise.all([App.api("/api/ranking/compare", cfg), App.api("/api/lcs/dp-table", cfg)]);
    } catch (e) {
      $("results").classList.add("hidden"); // jangan tampilkan hasil filter sebelumnya di bawah pesan error
      throw e;
    }
    show(res[0], res[1]);
    save(res[0], res[1], form.toQuery());
  }, "Menganalisis…");

  form.filtersLoaded.then(function () {
    if (!form.hasQuery) return;
    var last = App.store.get("lastRun");
    if (last && last.data && last.query === form.toQuery()) {
      show(last.data.compare, last.data.dp, last.at); // filter sama dengan analisis terakhir: pakai hasil tersimpan
    } else {
      run();
    }
  });
  window.addEventListener("hashchange", function () {
    var name = viewFromHash();
    if (!name) return;
    if ($("results").classList.contains("hidden")) { firstView = name; return; }
    select(name);
    tabList.dispatchEvent(new Event("slider:refresh"));
  });
})();
