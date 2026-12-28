/* Motion "pill meluncur": indikator mengikuti item yang disorot kursor, berubah menjadi gradasi lime,
   dan cahaya lime mengikuti posisi mouse. Saat kursor keluar, indikator kembali ke item aktif.
   Dipakai oleh navigasi utama (.nav), tab metrik grafik Performa, dan card halaman Analisis (.seg).
   Tanpa JS, item aktif tetap memakai gaya CSS biasa. */
(function () {
  "use strict";

  function slider(container, itemSelector, isActive) {
    var items = Array.prototype.slice.call(container.querySelectorAll(itemSelector));
    if (!items.length) return;
    function getActive() { return items.filter(isActive)[0] || null; }

    var indicator = document.createElement("span");
    indicator.className = "nav-indicator";
    indicator.setAttribute("aria-hidden", "true");
    container.insertBefore(indicator, container.firstChild);
    container.classList.add("has-indicator");

    var current = null;
    function moveTo(item, instant) {
      if (!item) { indicator.style.opacity = "0"; return; }
      if (instant) indicator.classList.add("no-anim");
      indicator.style.opacity = "1";
      indicator.style.width = item.offsetWidth + "px";
      indicator.style.height = item.offsetHeight + "px";
      indicator.style.transform = "translate(" + item.offsetLeft + "px," + item.offsetTop + "px)";
      if (current) current.classList.remove("is-current");
      item.classList.add("is-current");
      current = item;
      if (instant) { void indicator.offsetWidth; indicator.classList.remove("no-anim"); }
    }

    function hover(item) {
      container.classList.add("is-hovering");
      if (item !== current) {
        // Efek "jelly" singkat setiap kali indikator berpindah item.
        indicator.classList.remove("is-stretch");
        void indicator.offsetWidth;
        indicator.classList.add("is-stretch");
      }
      moveTo(item);
    }
    function rest() {
      container.classList.remove("is-hovering");
      moveTo(getActive());
    }

    items.forEach(function (it) {
      it.addEventListener("mouseenter", function () { hover(it); });
      it.addEventListener("focus", function () { hover(it); });
      it.addEventListener("blur", function () { if (!container.matches(":hover")) rest(); });
    });
    container.addEventListener("mouseleave", rest);
    // Setelah klik (mis. ganti tab metrik), item aktif berubah: sinkronkan bila kursor sudah tidak di atasnya.
    container.addEventListener("click", function () { setTimeout(function () { if (!container.matches(":hover")) rest(); }, 0); });

    // Cahaya mengikuti posisi kursor (koordinat relatif terhadap container).
    container.addEventListener("mousemove", function (ev) {
      var r = container.getBoundingClientRect();
      container.style.setProperty("--mx", (ev.clientX - r.left) + "px");
      container.style.setProperty("--my", (ev.clientY - r.top) + "px");
    });

    function remeasure() { moveTo(container.classList.contains("is-hovering") ? current : getActive(), true); }
    moveTo(getActive(), true);
    window.addEventListener("resize", remeasure);
    // Dikirim halaman saat container yang tadinya tersembunyi baru ditampilkan.
    container.addEventListener("slider:refresh", remeasure);
    // Dikirim halaman saat item aktif diganti lewat kode (mis. tombol panah), dengan animasi.
    container.addEventListener("slider:sync", function () { if (!container.matches(":hover")) rest(); });
    // Font bisa selesai dimuat setelah skrip jalan; ukur ulang agar lebar pill pas.
    if (document.fonts && document.fonts.ready) document.fonts.ready.then(remeasure);
    // Container yang tadinya tersembunyi (mis. hasil benchmark sebelum dijalankan) lebarnya 0,
    // sehingga pill tidak terlihat. Ukur ulang begitu ukurannya berubah atau container tampil.
    if (window.ResizeObserver) {
      new ResizeObserver(function () {
        if (container.offsetWidth) remeasure();
      }).observe(container);
    }
  }

  var nav = document.querySelector(".nav");
  if (nav) slider(nav, "a", function (a) { return a.classList.contains("active"); });

  document.querySelectorAll(".seg").forEach(function (seg) {
    slider(seg, ".seg-btn", function (b) { return b.getAttribute("aria-selected") === "true"; });
  });
})();
