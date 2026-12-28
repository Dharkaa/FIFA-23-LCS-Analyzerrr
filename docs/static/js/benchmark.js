/* Halaman Performance Analysis — benchmark + grafik Chart.js. */
(function () {
  "use strict";
  var $ = function (id) { return document.getElementById(id); };
  // Warna seri diambil dari CSS (--color-iterative / --color-recursive) agar satu sumber dengan tema.
  var css = getComputedStyle(document.documentElement);
  function cssVar(name, fallback) { return (css.getPropertyValue(name) || "").trim() || fallback; }
  var COLORS = { iterative: cssVar("--color-iterative", "#C6F27A"), recursive: cssVar("--color-recursive", "#F0A86A") };
  var INK = cssVar("--color-text", "#EEF3EA"), MUTED = cssVar("--chart-muted", "#96A38F"), GRID = cssVar("--chart-grid", "rgba(255,255,255,0.07)");
  var AXIS = cssVar("--chart-axis", "rgba(255,255,255,0.14)"), CROSSHAIR = cssVar("--chart-crosshair", "rgba(255,255,255,0.28)");
  var FONT = "Inter, system-ui, -apple-system, 'Segoe UI', sans-serif";
  var MONO = "ui-monospace, SFMono-Regular, Menlo, Consolas, monospace";
  var chart = null, metric = "time", hidden = [false, false];
  var last = null;

  var saved = App.store.get("benchConfig");
  if (saved) {
    $("b-sizes").value = saved.sizes.join(", ");
    $("b-reps").value = saved.repetitions;
    $("b-seed").value = saved.seed;
    $("b-pattern").value = saved.pattern;
  }

  function showError(msg) {
    $("bench-error").textContent = msg || "";
    $("bench-error").classList.toggle("hidden", !msg);
  }

  function readConfig() {
    var sizes = $("b-sizes").value.split(/[\s,;]+/).filter(Boolean).map(function (s) { return Number(s.replace(/\./g, "")); });
    var cfg = {
      sizes: sizes,
      repetitions: parseInt($("b-reps").value, 10),
      seed: parseInt($("b-seed").value, 10) || 0,
      pattern: $("b-pattern").value
    };
    if (!sizes.length || sizes.some(function (n) { return !Number.isInteger(n) || n <= 0; })) return [cfg, "Ukuran input harus bilangan bulat positif, dipisah koma."];
    if (sizes.some(function (n) { return n > App.limits.maxBenchmark; })) return [cfg, "Ukuran maksimum via website adalah " + App.fmtInt(App.limits.maxBenchmark) + "."];
    if (!(cfg.repetitions >= 1 && cfg.repetitions <= App.limits.maxRepetitions)) return [cfg, "Pengulangan harus 1–" + App.limits.maxRepetitions + "."];
    return [cfg, null];
  }

  $("bench-form").addEventListener("submit", async function (ev) {
    ev.preventDefault();
    var r = readConfig(), cfg = r[0];
    if (r[1]) { showError(r[1]); return; }
    showError(null);
    App.store.set("benchConfig", cfg);
    var cells = cfg.sizes.reduce(function (s, n) { return s + n * n; }, 0) * cfg.repetitions * 2;
    $("bench-note").textContent = cells > 2e8 ? "Benchmark besar — mungkin memakan waktu lebih dari semenit." : "";
    App.setBusy($("bench-btn"), true, "Mengukur…");
    try {
      last = await App.api("/api/benchmark", cfg);
      // Tampilkan dulu, baru gambar: grafik langsung dibuat dengan ukuran yang benar.
      $("results").classList.remove("hidden");
      render(last);
      $("bench-note").textContent = "Selesai dalam " + App.fmtInt(last.total_ms) + " ms.";
    } catch (e) {
      showError(e.message);
    } finally {
      App.setBusy($("bench-btn"), false);
    }
  });

  /* ---------- Grafik: satu kanvas, empat metrik (tab), legenda bisa diklik ---------- */
  var nfTip = function (v) {
    var d = v < 1 ? 3 : 2;
    return new Intl.NumberFormat("id-ID", { minimumFractionDigits: d, maximumFractionDigits: d }).format(v);
  };
  var nf1 = new Intl.NumberFormat("id-ID", { minimumFractionDigits: 1, maximumFractionDigits: 1 });

  // Nilai 0 ns berarti durasi di bawah resolusi timer: tidak digambar (null), bukan dianggap 0.
  var METRICS = {
    time: {
      title: "Visualisasi Pertumbuhan Running Time", unit: "ms", axis: "Running Time (milidetik / ms)",
      sub: "Perbandingan kurva waktu eksekusi (median) terhadap penambahan ukuran input n.",
      it: function (x) { return x.iterative_ns > 0 ? x.iterative_ns / 1e6 : null; },
      rec: function (x) { return x.recursive_memo_ns > 0 ? x.recursive_memo_ns / 1e6 : null; }
    },
    ops: {
      title: "Visualisasi Pertumbuhan Operasi Dasar", unit: "operasi", axis: "Total Operasi Dasar",
      sub: "Jumlah perbandingan elemen terhadap penambahan ukuran input n.",
      it: function (x) { return x.n * x.m; },
      rec: function (x) { return Math.round(x.recursive_cells_ratio * x.n * x.m); }
    },
    cell: {
      title: "Waktu per State", unit: "ns / state", axis: "Waktu per state (ns)",
      sub: "Waktu median ÷ (n × m). Garis yang cenderung datar menunjukkan pertumbuhan O(n × m).",
      it: function (x) { return x.iterative_ns > 0 ? perCell(x.iterative_ns, x) : null; },
      rec: function (x) { return x.recursive_memo_ns > 0 ? perCell(x.recursive_memo_ns, x) : null; }
    },
    mem: {
      title: "Alokasi Heap per Eksekusi", unit: "MB", axis: "Alokasi heap (MB)",
      sub: "Memori yang dialokasikan setiap kali algoritma dijalankan.",
      it: function (x) { return x.iterative_alloc_bytes / 1048576; },
      rec: function (x) { return x.recursive_memo_alloc_bytes / 1048576; }
    }
  };

  var METRIC_NOTES = {
    time: "",
    ops: "Iteratif menghitung semua n × m state. Rekursif hanya menghitung state yang dibutuhkan.",
    cell: "Kenaikan kecil pada n besar wajar karena akses memori melambat.",
    mem: "Tidak termasuk stack rekursi."
  };

  function nearlyEqual(a, b) { return a != null && b != null && Math.abs(a - b) <= 0.01 * Math.max(Math.abs(a), Math.abs(b), 1e-12); }

  // Garis vertikal putus-putus di posisi n yang sedang disorot.
  var crosshair = {
    id: "crosshair",
    afterDatasetsDraw: function (c) {
      var act = c.getActiveElements();
      if (!act.length) return;
      var x = act[0].element.x, a = c.chartArea, g = c.ctx;
      g.save();
      g.strokeStyle = CROSSHAIR; g.lineWidth = 1; g.setLineDash([3, 3]);
      g.beginPath(); g.moveTo(x, a.top); g.lineTo(x, a.bottom); g.stroke();
      g.restore();
    }
  };

  // Nama seri ditulis langsung di ujung garis (teks memakai warna teks, bukan warna seri).
  var endLabels = {
    id: "endLabels",
    afterDatasetsDraw: function (c) {
      var labels = [];
      c.data.datasets.forEach(function (ds, i) {
        if (!c.isDatasetVisible(i)) return;
        var meta = c.getDatasetMeta(i), k = ds.data.length - 1;
        while (k >= 0 && ds.data[k].y == null) k--;
        if (k < 0) return;
        labels.push({ x: meta.data[k].x, y: meta.data[k].y, v: ds.data[k].y, text: ds.shortLabel });
      });
      if (labels.length === 2 && nearlyEqual(labels[0].v, labels[1].v)) labels = [{ x: labels[0].x, y: labels[0].y, text: labels[0].v === labels[1].v ? "Iteratif = Rekursif" : "Iteratif ≈ Rekursif" }];
      if (labels.length === 2 && Math.abs(labels[0].y - labels[1].y) < 16) {
        var top = labels[0].y < labels[1].y ? labels[0] : labels[1];
        top.y -= 16 - Math.abs(labels[0].y - labels[1].y);
      }
      var g = c.ctx;
      g.save();
      g.font = "600 12px " + FONT; g.fillStyle = INK; g.textAlign = "right"; g.textBaseline = "bottom";
      labels.forEach(function (l) { g.fillText(l.text, l.x - 10, Math.max(c.chartArea.top + 12, l.y - 8)); });
      g.restore();
    }
  };

  // Tooltip HTML: nilai kedua seri + rasio rekursif terhadap iteratif.
  function externalTip(ctx) {
    var tip = $("chart-tip"), t = ctx.tooltip;
    if (!last || t.opacity === 0 || !t.dataPoints || !t.dataPoints.length) { tip.classList.add("hidden"); return; }
    var i = t.dataPoints[0].dataIndex, x = last.measurements[i], def = METRICS[metric];
    var a = def.it(x), b = def.rec(x);
    var fmtV = function (v) { return v == null ? "&lt; resolusi timer" : (metric === "ops" ? App.fmtInt(v) : nfTip(v)) + " " + def.unit; };
    var html = '<div class="tip-title">n = ' + App.fmtInt(x.n) + "</div>";
    if (!hidden[0]) html += '<div class="tip-row"><span class="tip-key"><i class="tip-dot" style="background:' + COLORS.iterative + '"></i>Iteratif</span><b>' + fmtV(a) + "</b></div>";
    if (!hidden[1]) html += '<div class="tip-row"><span class="tip-key"><i class="tip-dot sq" style="background:' + COLORS.recursive + '"></i>Rekursif</span><b>' + fmtV(b) + "</b></div>";
    var note;
    if (metric === "ops") note = "Rekursif menghitung " + App.fmtPct(100 * b / a) + " dari operasi iteratif";
    else if (metric === "mem") note = nearlyEqual(a, b) ? "Alokasi heap sama" : "Alokasi heap rekursif " + nf1.format(b / a) + "× iteratif";
    else if (a == null || b == null) note = "Rasio tidak dihitung (di bawah resolusi timer)";
    else if (b >= a) note = "Rekursif " + nf1.format(b / a) + "× lebih lambat";
    else note = "Rekursif " + nf1.format(a / b) + "× lebih cepat";
    html += '<div class="tip-note">' + note + "</div>";
    tip.innerHTML = html;
    tip.classList.remove("hidden");
    var box = ctx.chart.canvas.parentNode.clientWidth, w = tip.offsetWidth, cx = t.caretX;
    tip.style.left = (cx + 14 + w > box ? Math.max(0, cx - 14 - w) : cx + 14) + "px";
  }

  function nLabel(x) { return "n = " + App.fmtInt(x.n); }

  function drawChart() {
    if (!last) return;
    var m = last.measurements, def = METRICS[metric];
    $("chart-title").textContent = def.title;
    $("chart-sub").textContent = def.sub;
    $("chart-tip").classList.add("hidden");
    var ds = function (label, short, f, color, shape, dash, order, i) {
      return {
        label: label, shortLabel: short, order: order, hidden: hidden[i],
        data: m.map(function (x) { return { x: nLabel(x), y: f(x) }; }),
        borderColor: color, backgroundColor: color, fill: false, borderDash: dash,
        // "monotone": garis melengkung halus tetapi tidak pernah melewati nilai titik di sekitarnya.
        borderWidth: 2.5, cubicInterpolationMode: "monotone", spanGaps: true,
        // Segitiga dibuat sedikit lebih besar agar luasnya setara dengan titik bulat.
        pointStyle: shape, pointRadius: shape === "triangle" ? 6 : 4.5, pointHoverRadius: shape === "triangle" ? 8.5 : 7,
        pointBackgroundColor: color, pointBorderColor: "#111912", pointBorderWidth: 2, pointHoverBorderWidth: 2
      };
    };
    if (chart) chart.destroy();
    // Rekursif (order 0) digambar di atas iteratif agar garis putus-putus tetap terlihat saat berimpit.
    chart = new Chart($("chart"), {
      type: "line",
      data: {
        labels: m.map(nLabel),
        datasets: [
          ds("Iteratif (Bottom-Up)", "Iteratif", def.it, COLORS.iterative, "circle", [], 1, 0),
          ds("Rekursif + Memoization", "Rekursif", def.rec, COLORS.recursive, "triangle", [7, 5], 0, 1)
        ]
      },
      options: {
        responsive: true, maintainAspectRatio: false,
        animation: { duration: 350 },
        interaction: { mode: "index", intersect: false },
        layout: { padding: { top: 6, right: 12 } },
        plugins: { legend: { display: false }, tooltip: { enabled: false, external: externalTip } },
        scales: {
          x: {
            // Sumbu kategori: jarak antar ukuran n dibuat sama, sehingga n kecil tidak menumpuk di kiri.
            type: "category", grid: { display: false }, border: { color: AXIS },
            title: { display: true, text: "Ukuran Input (n = m, jumlah pemain)", color: MUTED, font: { family: FONT, size: 12 } },
            ticks: { color: MUTED, font: { family: MONO } }
          },
          y: {
            beginAtZero: true, grid: { color: GRID }, border: { color: AXIS },
            title: { display: true, text: def.axis, color: MUTED, font: { family: FONT, size: 12 } },
            ticks: { color: MUTED, font: { family: MONO }, callback: function (v) { return new Intl.NumberFormat("id-ID", { maximumFractionDigits: 3 }).format(v); } }
          }
        }
      },
      plugins: [crosshair, endLabels]
    });
    var zero = m.some(function (x) { return x.iterative_ns <= 0 || x.recursive_memo_ns <= 0; });
    $("chart-foot").classList.toggle("hidden", !(zero && (metric === "time" || metric === "cell")));
    $("metric-note").textContent = METRIC_NOTES[metric];
  }

  document.querySelectorAll(".seg-btn").forEach(function (btn) {
    btn.addEventListener("click", function () {
      metric = btn.dataset.metric;
      document.querySelectorAll(".seg-btn").forEach(function (b) { b.setAttribute("aria-selected", String(b === btn)); });
      drawChart();
    });
  });
  document.querySelectorAll(".legend-pill").forEach(function (btn) {
    btn.addEventListener("click", function () {
      var i = Number(btn.dataset.series);
      hidden[i] = !hidden[i];
      btn.setAttribute("aria-pressed", String(!hidden[i]));
      if (chart) { chart.setDatasetVisibility(i, !hidden[i]); chart.update(); }
      $("chart-tip").classList.add("hidden");
    });
  });
  $("chart").addEventListener("mouseleave", function () { $("chart-tip").classList.add("hidden"); });

  // Unduh PNG: judul + grafik di atas latar kartu (kanvas asli transparan).
  $("chart-png").addEventListener("click", function () {
    if (!last || !chart) return;
    // Gambar ulang tanpa animasi supaya sorotan kursor tidak ikut terunduh.
    drawChart(); chart.stop(); chart.update("none");
    var src = $("chart"), k = src.width / src.clientWidth, pad = 24 * k, head = 64 * k;
    var out = document.createElement("canvas"), g = out.getContext("2d");
    out.width = src.width + 2 * pad; out.height = src.height + head + 2 * pad;
    g.fillStyle = cssVar("--color-surface", "#1E1E1E"); g.fillRect(0, 0, out.width, out.height);
    g.textBaseline = "top";
    g.fillStyle = INK; g.font = "600 " + 18 * k + "px " + FONT;
    g.fillText(METRICS[metric].title, pad, pad, src.width);
    g.fillStyle = MUTED; g.font = 12 * k + "px " + FONT;
    g.fillText(last.pattern_label + " · seed " + last.seed + " · " + last.repetitions + " pengulangan", pad, pad + 28 * k, src.width);
    g.drawImage(src, pad, pad + head);
    var a = document.createElement("a");
    a.href = out.toDataURL("image/png");
    a.download = "grafik_" + metric + "_" + last.pattern + "_seed" + last.seed + ".png";
    document.body.appendChild(a); a.click(); a.remove();
  });

  /* ---------- Kartu ringkasan ---------- */
  function setKpi(k, label, value, sub) {
    $(k + "-label").textContent = label; $(k + "-value").textContent = value; $(k + "-sub").textContent = sub;
  }
  function kpis(m) {
    // 1. Rasio kecepatan pada n terbesar yang kedua waktunya terukur.
    var both = m.filter(function (x) { return x.iterative_ns > 0 && x.recursive_memo_ns > 0; });
    if (!both.length) {
      setKpi("k1", "Perbandingan kecepatan", "–", "Semua waktu di bawah resolusi timer; gunakan n lebih besar.");
    } else {
      var b = both[both.length - 1], r = b.recursive_memo_ns / b.iterative_ns;
      setKpi("k1", r >= 1 ? "Iteratif lebih cepat" : "Rekursif lebih cepat", nf1.format(r >= 1 ? r : 1 / r) + "×",
        "pada n = " + App.fmtInt(b.n) + ": " + App.fmtMs(b.iterative_ns) + " vs " + App.fmtMs(b.recursive_memo_ns));
    }
    // 2. Rentang waktu per sel untuk n ≥ 100 (bukti empiris O(n × m)).
    var big = both.filter(function (x) { return x.n >= 100; });
    if (big.length < 2) {
      setKpi("k2", "Waktu per state, iteratif (n ≥ 100)", "–", "Butuh ≥ 2 ukuran n ≥ 100 yang waktunya terukur.");
    } else {
      var rng = function (key) {
        var v = big.map(function (x) { return perCell(x[key], x); });
        return [Math.min.apply(null, v), Math.max.apply(null, v)];
      };
      var it = rng("iterative_ns"), rec = rng("recursive_memo_ns");
      var span = function (r) { return nf1.format(r[0]) === nf1.format(r[1]) ? nf1.format(r[0]) : nf1.format(r[0]) + "–" + nf1.format(r[1]); };
      var stable = it[1] / it[0] <= 2 && rec[1] / rec[0] <= 2;
      setKpi("k2", "Waktu per state, iteratif (n ≥ 100)", span(it) + " ns",
        "rekursif " + span(rec) + " ns" + (stable ? " · stabil, sesuai O(n × m)" : ""));
    }
    // 3. Alokasi heap (TotalAlloc) pada n terbesar.
    var lg = m[m.length - 1];
    var same = nearlyEqual(lg.iterative_alloc_bytes, lg.recursive_memo_alloc_bytes);
    setKpi("k3", "Alokasi heap per eksekusi", App.fmtBytes(lg.iterative_alloc_bytes),
      "pada n = " + App.fmtInt(lg.n) + (same ? ", sama untuk kedua implementasi" : " · rekursif " + App.fmtBytes(lg.recursive_memo_alloc_bytes)));
  }

  var nfCell = new Intl.NumberFormat("id-ID", { minimumFractionDigits: 2, maximumFractionDigits: 2 });
  function perCell(ns, x) { return ns / Math.max(1, x.n * x.m); }
  function fmtNsCell(ns, x) { return nfCell.format(perCell(ns, x)) + " ns"; }

  // Waktu per sel = waktu ÷ (n × m). Bila O(n × m) berlaku, nilainya relatif stabil saat n membesar.
  function perCellNote(m) {
    var big = m.filter(function (x) { return x.n >= 100; });
    var el = $("per-cell-note");
    if (big.length < 2) {
      el.textContent = "Jalankan minimal dua ukuran n ≥ 100 untuk melihat apakah waktu per state stabil.";
      return;
    }
    function range(key) {
      var v = big.map(function (x) { return perCell(x[key], x); });
      return [Math.min.apply(null, v), Math.max.apply(null, v)];
    }
    var it = range("iterative_ns"), rec = range("recursive_memo_ns");
    var sizeRatio = big[big.length - 1].n * big[big.length - 1].m / (big[0].n * big[0].m);
    var stable = it[1] / it[0] <= 2 && rec[1] / rec[0] <= 2;
    el.textContent = "Dari n = " + App.fmtInt(big[0].n) + " ke " + App.fmtInt(big[big.length - 1].n) + ", jumlah state naik " +
      nfCell.format(sizeRatio).replace(/,00$/, "") + "×, sedangkan waktu per state berkisar " +
      nfCell.format(it[0]) + "–" + nfCell.format(it[1]) + " ns (iteratif) dan " + nfCell.format(rec[0]) + "–" + nfCell.format(rec[1]) + " ns (rekursif). " +
      (stable ? "Nilainya relatif stabil, sesuai dengan pertumbuhan O(n × m)."
        : "Nilainya masih bervariasi; tambah pengulangan atau tutup aplikasi lain, lalu ukur ulang.");
  }

  function render(d) {
    // Urutkan menurut n agar garis tidak bolak-balik bila ukuran diketik tidak berurutan.
    d.measurements.sort(function (a, b) { return a.n - b.n; });
    perCellNote(d.measurements);
    var m = d.measurements;
    kpis(m);
    drawChart();

    METRIC_NOTES.time = "Median dari " + d.repetitions + " pengulangan per ukuran (seed " + d.seed + ").";
    $("metric-note").textContent = METRIC_NOTES[metric];
    $("bench-sub").textContent = d.pattern_label + " · seed " + d.seed + " · " + d.repetitions + " pengulangan per ukuran · waktu = median";
    $("tb-bench").innerHTML = m.map(function (x) {
      var ratio = x.iterative_ns > 0 ? (x.recursive_memo_ns / x.iterative_ns) : 0;
      return "<tr>" +
        '<td class="r">' + App.fmtInt(x.n) + '</td><td class="r">' + App.fmtInt(x.m) + '</td><td class="r">' + App.fmtInt(x.lcs_length) + "</td>" +
        '<td class="r">' + App.fmtMs(x.iterative_ns) + '</td><td class="r">' + App.fmtMs(x.recursive_memo_ns) + "</td>" +
        '<td class="r">' + fmtNsCell(x.iterative_ns, x) + '</td><td class="r">' + fmtNsCell(x.recursive_memo_ns, x) + "</td>" +
        '<td class="r">' + (ratio > 0 && x.recursive_memo_ns > 0 ? ratio.toFixed(2).replace(".", ",") + "×" : "–") + "</td>" +
        '<td class="r">' + App.fmtBytes(x.iterative_alloc_bytes) + '</td><td class="r">' + App.fmtBytes(x.recursive_memo_alloc_bytes) + "</td>" +
        '<td class="r">' + App.fmtPct(100 * x.recursive_cells_ratio) + "</td>" +
        "<td>" + (x.valid ? '<span class="badge badge-success">✓ valid</span>' : '<span class="badge badge-error">✗</span>') + "</td></tr>";
    }).join("");

    var e = d.environment;
    $("env").innerHTML =
      "<dt>Versi Go</dt><dd>" + App.esc(e.go_version) + "</dd>" +
      "<dt>Sistem operasi</dt><dd>" + App.esc(e.os + "/" + e.arch) + "</dd>" +
      "<dt>CPU</dt><dd>" + App.esc((e.cpu_model || "–") + " · " + e.num_cpu + " core") + "</dd>" +
      "<dt>Pola input</dt><dd>" + App.esc(d.pattern_label) + "</dd>" +
      "<dt>Seed</dt><dd>" + d.seed + "</dd>" +
      "<dt>Pengulangan</dt><dd>" + d.repetitions + " kali per ukuran, diambil mediannya</dd>";
  }

  $("export").addEventListener("click", function () {
    if (!last) return;
    var rows = [["n", "m", "lcs_length", "iterative_median_ns", "recursive_memo_median_ns", "iterative_ns_per_potential_state", "recursive_ns_per_potential_state", "iterative_min_ns", "recursive_memo_min_ns",
      "iterative_heap_alloc_bytes", "recursive_memo_heap_alloc_bytes", "recursive_states_computed_ratio", "iterative_runs_per_sample", "recursive_memo_runs_per_sample", "valid"]];
    last.measurements.forEach(function (x) {
      rows.push([x.n, x.m, x.lcs_length, x.iterative_ns, x.recursive_memo_ns, perCell(x.iterative_ns, x).toFixed(4), perCell(x.recursive_memo_ns, x).toFixed(4), x.iterative_min_ns, x.recursive_memo_min_ns,
        x.iterative_alloc_bytes, x.recursive_memo_alloc_bytes, x.recursive_cells_ratio.toFixed(4), x.iterative_runs_per_sample || 1, x.recursive_memo_runs_per_sample || 1, x.valid]);
    });
    rows.push([]);
    rows.push(["pattern", last.pattern], ["seed", last.seed], ["repetitions", last.repetitions],
      ["go_version", last.environment.go_version], ["os", last.environment.os + "/" + last.environment.arch],
      ["cpu", last.environment.cpu_model], ["num_cpu", last.environment.num_cpu]);
    App.downloadCSV("benchmark_" + last.pattern + "_seed" + last.seed + ".csv", rows);
  });
})();
