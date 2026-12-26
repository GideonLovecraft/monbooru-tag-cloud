/* Tag Atlas composition: a seeded, collision-free cloud of real links.
   Without this script (or below 1000px) the server-rendered weighted flow stays. */
(function () {
  "use strict";

  var GOLDEN = Math.PI * (3 - Math.sqrt(5));
  var MIN_PACK_WIDTH = 1000;
  var MAX_PACK_TAGS = 1000;
  var PRESET_KEY = "monbooru_tag_cloud_presets_v1";
  // Rotated text leaves spare ellipse area, so aim the source ellipse wider
  // than the final desired 1:1 silhouette.
  var CLOUD_ASPECT = 1.6;
  var state = new WeakMap();
  var pageSeed = (Math.random() * 0x100000000) >>> 0;

  var FONT_STACKS = {
    ui: "var(--font-ui)",
    serif: "Georgia, 'Times New Roman', serif",
    quill: "'Bookbooru Quill', 'Bookbooru Quill Cyrillic', var(--font-ui)",
    hand: "'Bookbooru Hand Cyrillic', var(--font-ui)",
    gothic: "'Bookbooru Gothic', 'Bookbooru Gothic Cyrillic', var(--font-ui)",
    greengoth: "'Bookbooru Greengoth', var(--font-ui)",
    ruslan: "'Bookbooru Gothic Cyrillic', var(--font-ui)",
    marck: "'Bookbooru Quill Cyrillic', var(--font-ui)",
    impact: "Impact, 'Arial Black', sans-serif",
    arialblack: "'Arial Black', Impact, sans-serif",
    trebuchet: "'Trebuchet MS', Verdana, sans-serif",
    verdana: "Verdana, Tahoma, sans-serif",
    tahoma: "Tahoma, Verdana, sans-serif",
    comic: "'Comic Sans MS', 'Comic Sans', cursive",
    courier: "'Courier New', Courier, monospace",
    palatino: "'Palatino Linotype', 'Book Antiqua', Palatino, serif",
    cambria: "Cambria, Georgia, serif",
    constantia: "Constantia, Georgia, serif",
    segoepr: "'Segoe Print', 'Bradley Hand', 'Comic Sans MS', cursive",
    segoesc: "'Segoe Script', 'Lucida Handwriting', cursive",
    gabriola: "Gabriola, Georgia, serif",
    bahnschrift: "Bahnschrift, 'DIN Alternate', 'Arial Narrow', sans-serif",
    candara: "Candara, Optima, 'Segoe UI', sans-serif",
    corbel: "Corbel, 'Segoe UI', sans-serif",
    segoeui: "'Segoe UI', var(--font-ui)"
  };
  var RANDOM_FONTS = Object.keys(FONT_STACKS);
  var FONT_SCALE = {
    ui: 1, serif: 0.98, hand: 1.06, quill: 1.36, gothic: 1.05,
    greengoth: 1.04, ruslan: 1.04, marck: 1.05
  };

  function hash(str) {
    var h = 2166136261;
    for (var i = 0; i < str.length; i++) {
      h ^= str.charCodeAt(i);
      h = Math.imul(h, 16777619);
    }
    return h >>> 0;
  }

  function randomHash(str) { return (hash(str) ^ pageSeed) >>> 0; }

  function tagName(el) {
    var n = el.querySelector(".tag-cloud-name");
    return n ? n.textContent : "";
  }

  function Grid(cell, gap) {
    this.cell = cell;
    this.gap = gap;
    this.cells = new Map();
  }

  Grid.prototype.key = function (x, y) { return x + "," + y; };

  Grid.prototype.insert = function (rect) {
    var g = this.gap;
    var x0 = Math.floor((rect.x - g) / this.cell);
    var x1 = Math.floor((rect.x + rect.w + g) / this.cell);
    var y0 = Math.floor((rect.y - g) / this.cell);
    var y1 = Math.floor((rect.y + rect.h + g) / this.cell);
    for (var x = x0; x <= x1; x++) {
      for (var y = y0; y <= y1; y++) {
        var key = this.key(x, y);
        var bucket = this.cells.get(key);
        if (!bucket) this.cells.set(key, bucket = []);
        bucket.push(rect);
      }
    }
  };

  function obbHit(a, b) {
    var dx = a.cx - b.cx, dy = a.cy - b.cy;
    var axes = [
      [a.cos, a.sin], [-a.sin, a.cos],
      [b.cos, b.sin], [-b.sin, b.cos]
    ];
    for (var i = 0; i < 4; i++) {
      var ux = axes[i][0], uy = axes[i][1];
      var dist = Math.abs(dx * ux + dy * uy);
      var ar = a.hw * Math.abs(a.cos * ux + a.sin * uy) +
        a.hh * Math.abs(-a.sin * ux + a.cos * uy);
      var br = b.hw * Math.abs(b.cos * ux + b.sin * uy) +
        b.hh * Math.abs(-b.sin * ux + b.cos * uy);
      if (dist >= ar + br - 0.01) return false;
    }
    return true;
  }

  function angleFor(el, mode) {
    if (mode === "horizontal") return 0;
    var h = randomHash(tagName(el) + "|" + (el.dataset.category || "") + "|angle");
    var roll = h % 100;
    var vertical = (h & 2) ? 90 : -90;
    if (mode === "hv25") return roll < 25 ? vertical : 0;
    if (mode === "hv50") return roll < 50 ? vertical : 0;
    if (roll < 28) return 0;
    if (roll < 48) return vertical;
    var angled = [15, 22.5, 30, 45][(h >>> 4) & 3];
    return (h & 8) ? angled : -angled;
  }

  function clearElement(el) {
    el.style.left = "";
    el.style.top = "";
    el.style.transform = "";
    el.style.fontSize = "";
    el.style.fontFamily = "";
    el.style.lineHeight = "";
  }

  function clearContainer(container, items) {
    container.classList.remove("is-packed");
    container.style.height = "";
    for (var i = 0; i < items.length; i++) {
      items[i].style.left = "";
      items[i].style.top = "";
      items[i].style.transform = "";
    }
  }

  function readConfig(page) {
    var size = Number(page.dataset.size);
    var spread = Number(page.dataset.spread);
    var gap = Number(page.dataset.gap);
    return {
      placement: page.dataset.placement || "popularity",
      angle: page.dataset.angle || "random",
      font: page.dataset.font || "random",
      size: isFinite(size) ? Math.max(40, Math.min(140, size)) : 100,
      spread: isFinite(spread) ? Math.max(0, Math.min(100, spread)) : 70,
      gap: isFinite(gap) ? Math.max(0, Math.min(32, gap)) : 0
    };
  }

  function setTypography(tags, cfg, packed) {
    var low = Infinity, high = 0;
    var usages = new Array(tags.length);
    for (var i = 0; i < tags.length; i++) {
      var u = Number(tags[i].dataset.usage) || 1;
      usages[i] = u;
      if (u < low) low = u;
      if (u > high) high = u;
    }
    var lowSize = 20 - cfg.spread * 0.06;
    var highSize = 20 + cfg.spread * 0.52;
    var fontByCategory = {};
    if (cfg.font === "random") {
      var categories = [];
      for (var c = 0; c < tags.length; c++) {
        var cat = tags[c].dataset.category || "";
        if (categories.indexOf(cat) === -1) categories.push(cat);
      }
      categories.sort();
      var pool = RANDOM_FONTS.slice();
      var rng = pageSeed || 1;
      for (var k = pool.length - 1; k > 0; k--) {
        rng = (Math.imul(rng, 1664525) + 1013904223) >>> 0;
        var pick = rng % (k + 1);
        var swap = pool[k];
        pool[k] = pool[pick];
        pool[pick] = swap;
      }
      for (var cIndex = 0; cIndex < categories.length; cIndex++) {
        fontByCategory[categories[cIndex]] = pool[cIndex % pool.length];
      }
    }
    for (var j = 0; j < tags.length; j++) {
      var el = tags[j];
      if (!packed) {
        clearElement(el);
        continue;
      }
      var t = high > low ?
        (Math.log1p(usages[j]) - Math.log1p(low)) / (Math.log1p(high) - Math.log1p(low)) : 0.55;
      var font = cfg.font === "random" ? (fontByCategory[el.dataset.category || ""] || "ui") : cfg.font;
      var size = (lowSize + (highSize - lowSize) * t) * (FONT_SCALE[font] || 1) * (cfg.size / 100);
      el.style.fontSize = size.toFixed(1) + "px";
      el.style.fontFamily = FONT_STACKS[font];
      el.style.lineHeight = "1";
      el.style.transform = "";
      el.style.left = "";
      el.style.top = "";
    }
  }

  function measure(items, cfg) {
    return items.map(function (el) {
      var angle = angleFor(el, cfg.angle);
      var rad = angle * Math.PI / 180;
      var w = el.offsetWidth;
      var h = el.offsetHeight;
      var cos = Math.cos(rad), sin = Math.sin(rad);
      return {
        el: el,
        angle: angle,
        cos: cos,
        sin: sin,
        w: Math.ceil(w),
        h: Math.ceil(h),
        bw: Math.ceil(w * Math.abs(cos) + h * Math.abs(sin)),
        bh: Math.ceil(w * Math.abs(sin) + h * Math.abs(cos))
      };
    });
  }

  function tryPack(entries, width, height, pad, gap, rx) {
    // Pack around the vertical centre of the board, not a top-heavy blob.
    var cy = height * 0.5;
    if (rx <= 0 || cy <= pad) return null;

    var grid = new Grid(72, gap);
    var placed = [];
    var samples = Math.max(1200, Math.ceil(rx * (height / 2 - pad) / 22));
    var sampleX = new Float64Array(samples);
    var sampleY = new Float64Array(samples);
    for (var s = 0; s < samples; s++) {
      var st = Math.sqrt((s + 0.5) / samples);
      var sa = s * GOLDEN;
      sampleX[s] = Math.cos(sa) * st;
      sampleY[s] = Math.sin(sa) * st;
    }

    for (var i = 0; i < entries.length; i++) {
      var e = entries[i];
      var reachX = rx - e.bw / 2;
      var reachUp = cy - pad - e.bh / 2;
      var reachDown = height - pad - cy - e.bh / 2;
      if (reachX < 0 || reachUp < 0 || reachDown < 0) return null;

      var found = null;
      var phase = i * GOLDEN;
      var cp = Math.cos(phase), sp = Math.sin(phase);
      for (var step = 0; step < samples; step++) {
        var ux = sampleX[step] * cp - sampleY[step] * sp;
        var uy = sampleX[step] * sp + sampleY[step] * cp;
        var centerX = width / 2 + ux * reachX;
        var centerY = cy + uy * (uy < 0 ? reachUp : reachDown);
        var x = centerX - e.bw / 2;
        var y = centerY - e.bh / 2;
        if (x < pad || y < pad || x + e.bw > width - pad || y + e.bh > height - pad) continue;
        var rect = {
          x: x, y: y, w: e.bw, h: e.bh,
          cx: centerX, cy: centerY,
          hw: e.w / 2 + gap / 2, hh: e.h / 2 + gap / 2,
          cos: e.cos, sin: e.sin, entry: e
        };
        var collision = false;
        for (var gx = Math.floor((x - gap) / grid.cell); gx <= Math.floor((x + e.bw + gap) / grid.cell) && !collision; gx++) {
          for (var gy = Math.floor((y - gap) / grid.cell); gy <= Math.floor((y + e.bh + gap) / grid.cell) && !collision; gy++) {
            var bucket = grid.cells.get(grid.key(gx, gy));
            if (!bucket) continue;
            for (var q = 0; q < bucket.length; q++) {
              if (obbHit(rect, bucket[q])) { collision = true; break; }
            }
          }
        }
        if (!collision) {
          found = rect;
          break;
        }
      }
      if (!found) return null;
      grid.insert(found);
      placed.push(found);
    }
    return placed;
  }

  function layout(container, items, cfg, force) {
    var width = container.clientWidth;
    var previous = state.get(container);
    if (!force && previous && previous.width === width) return;
    clearContainer(container, items);
    if (width < MIN_PACK_WIDTH || items.length < 3 || items.length > MAX_PACK_TAGS) {
      state.set(container, { width: width });
      return;
    }

    var entries = measure(items, cfg);
    if (cfg.placement === "random") {
      entries.forEach(function (e) {
        e.order = randomHash((e.el.dataset.category || "") + "|" + tagName(e.el) + "|placement");
      });
      entries.sort(function (a, b) { return a.order - b.order; });
    }
    var gap = cfg.gap;
    var pad = 26;
    var largestH = entries.reduce(function (m, e) { return Math.max(m, e.bh); }, 0);
    var area = entries.reduce(function (sum, e) {
      return sum + (e.w + gap) * (e.h + gap);
    }, 0);
    var fill = cfg.angle === "horizontal" ? 0.75 : 0.68;
    var maxRx = width / 2 - pad;
    var minRx = entries.reduce(function (m, e) { return Math.max(m, e.bw / 2); }, 0) + 8;
    var aspectRx = Math.sqrt(CLOUD_ASPECT * area / (Math.PI * fill));
    var rx = Math.min(maxRx, Math.max(minRx, aspectRx));
    if (rx < minRx) {
      state.set(container, { width: width });
      return;
    }
    var packed = null, height = 0, lastPacked = null, lastHeight = 0;
    for (var tune = 0; tune < 4; tune++) {
      var ry = Math.max(largestH / 2 + 12, area / (Math.PI * rx * fill));
      height = Math.ceil(ry * 2 + pad * 2);
      packed = null;
      for (var attempt = 0; attempt < 18; attempt++) {
        packed = tryPack(entries, width, height, pad, gap, rx);
        if (packed) break;
        height = Math.ceil(height * 1.16 + 24);
      }
      if (!packed) break;
      lastPacked = packed;
      lastHeight = height;
      var fitMinX = Infinity, fitMaxX = -Infinity, fitMinY = Infinity, fitMaxY = -Infinity;
      for (var fit = 0; fit < packed.length; fit++) {
        fitMinX = Math.min(fitMinX, packed[fit].x);
        fitMaxX = Math.max(fitMaxX, packed[fit].x + packed[fit].w);
        fitMinY = Math.min(fitMinY, packed[fit].y);
        fitMaxY = Math.max(fitMaxY, packed[fit].y + packed[fit].h);
      }
      var ratio = (fitMaxX - fitMinX) / (fitMaxY - fitMinY);
      if (ratio >= 0.92 && ratio <= 1.14) break;
      var nextRx = Math.min(maxRx, Math.max(minRx, rx * Math.sqrt(1.03 / ratio)));
      if (Math.abs(nextRx - rx) < 0.5) break;
      rx = nextRx;
    }
    if (!packed && lastPacked) { packed = lastPacked; height = lastHeight; }
    if (!packed) {
      state.set(container, { width: width });
      return;
    }

    var minX = Infinity, maxX = -Infinity, minY = Infinity, maxY = -Infinity;
    for (var b = 0; b < packed.length; b++) {
      minX = Math.min(minX, packed[b].x);
      maxX = Math.max(maxX, packed[b].x + packed[b].w);
      minY = Math.min(minY, packed[b].y);
      maxY = Math.max(maxY, packed[b].y + packed[b].h);
    }
    var shiftX = (width - (maxX - minX)) / 2 - minX;
    var shiftY = (height - (maxY - minY)) / 2 - minY;
    container.style.height = height + "px";
    container.classList.add("is-packed");
    for (var i = 0; i < packed.length; i++) {
      var p = packed[i];
      var e = p.entry;
      p.cx += shiftX;
      p.cy += shiftY;
      e.el.style.left = (p.cx - e.w / 2).toFixed(1) + "px";
      e.el.style.top = (p.cy - e.h / 2).toFixed(1) + "px";
      e.el.style.transform = e.angle ? "rotate(" + e.angle + "deg)" : "";
    }
    state.set(container, { width: width });
  }

  function layoutAll(force) {
    var page = document.getElementById("tag-cloud-page");
    if (!page) return;
    var cfg = readConfig(page);
    var containers = Array.prototype.slice.call(page.querySelectorAll(".tag-cloud-tags"));
    var tags = Array.prototype.slice.call(page.querySelectorAll(".tag-cloud-tag"));
    var packed = containers.some(function (c) {
      return c.clientWidth >= MIN_PACK_WIDTH && c.children.length >= 3 && c.children.length <= MAX_PACK_TAGS;
    });
    setTypography(tags, cfg, packed);
    for (var i = 0; i < containers.length; i++) {
      layout(containers[i], Array.prototype.slice.call(containers[i].children), cfg, force);
    }
  }

  var arrangePending = false;
  var arrangeForce = false;
  function arrange(force) {
    var page = document.getElementById("tag-cloud-page");
    if (!page) return;
    if (page.querySelectorAll(".tag-cloud-tag").length < 120) {
      layoutAll(force);
      return;
    }
    if (arrangePending) {
      arrangeForce = arrangeForce || !!force;
      return;
    }
    arrangePending = true;
    page.classList.add("is-arranging");
    page.setAttribute("aria-busy", "true");
    var exportButton = document.getElementById("tag-cloud-export");
    if (exportButton) exportButton.disabled = true;
    // Let the browser paint the status before the synchronous packer runs.
    window.requestAnimationFrame(function () {
      window.setTimeout(function () {
        try { layoutAll(force); }
        finally {
          page.classList.remove("is-arranging");
          page.removeAttribute("aria-busy");
          arrangePending = false;
          if (exportButton) exportButton.disabled = false;
          if (arrangeForce) {
            arrangeForce = false;
            arrange(true);
          }
        }
      }, 20);
    });
  }

  function loadSavedPresets() {
    try {
      var parsed = JSON.parse(localStorage.getItem(PRESET_KEY) || "[]");
      if (!Array.isArray(parsed)) return [];
      return parsed.filter(function (p) {
        return p && typeof p.name === "string" && typeof p.query === "string";
      });
    } catch (e) {
      return [];
    }
  }

  function storeSavedPresets(presets) {
    try { localStorage.setItem(PRESET_KEY, JSON.stringify(presets)); } catch (e) {}
  }

  function paintSavedPresets(select, presets) {
    select.textContent = "";
    var placeholder = document.createElement("option");
    placeholder.value = "";
    placeholder.textContent = presets.length ? "Saved presets…" : "No saved presets";
    select.appendChild(placeholder);
    for (var i = 0; i < presets.length; i++) {
      var option = document.createElement("option");
      option.value = String(i);
      option.textContent = presets[i].name;
      select.appendChild(option);
    }
    select.disabled = presets.length === 0;
  }

  function setupCloudActions(page) {
    var actions = document.getElementById("tag-cloud-actions");
    var select = document.getElementById("tag-cloud-saved");
    var saveButton = document.getElementById("tag-cloud-save");
    var exportButton = document.getElementById("tag-cloud-export");
    if (!actions || !select || !saveButton || !exportButton) return;
    var presets = loadSavedPresets();
    paintSavedPresets(select, presets);
    actions.hidden = false;

    select.addEventListener("change", function () {
      if (select.value === "") return;
      var preset = presets[Number(select.value)];
      if (preset) window.location.assign(window.location.pathname + (preset.query ? "?" + preset.query : ""));
    });

    saveButton.addEventListener("click", function () {
      var suggested = "Tag cloud " + (presets.length + 1);
      var name = window.prompt("Name this saved preset:", suggested);
      if (name === null) return;
      name = name.trim().slice(0, 80);
      if (!name) return;
      var query = new URLSearchParams(window.location.search).toString();
      var existing = -1;
      for (var i = 0; i < presets.length; i++) {
        if (presets[i].name.toLowerCase() === name.toLowerCase()) { existing = i; break; }
      }
      if (existing >= 0) {
        presets[existing] = { name: name, query: query };
      } else {
        presets.push({ name: name, query: query });
        existing = presets.length - 1;
      }
      storeSavedPresets(presets);
      paintSavedPresets(select, presets);
      select.value = String(existing);
      saveButton.textContent = "Saved";
      window.setTimeout(function () { saveButton.textContent = "Save"; }, 1200);
    });

    exportButton.addEventListener("click", function () {
      var canvas = renderCloudCanvas(page);
      if (!canvas || !canvas.toBlob) return;
      canvas.toBlob(function (blob) {
        if (!blob) return;
        var url = URL.createObjectURL(blob);
        var link = document.createElement("a");
        link.href = url;
        link.download = "bookbooru-tag-cloud.png";
        document.body.appendChild(link);
        link.click();
        link.remove();
        window.setTimeout(function () { URL.revokeObjectURL(url); }, 1500);
        exportButton.textContent = "Exported";
        window.setTimeout(function () { exportButton.textContent = "Export PNG"; }, 1200);
      }, "image/png");
    });
  }

  function cloudBackground() {
    var color = window.getComputedStyle(document.body).backgroundColor;
    if (!color || color === "rgba(0, 0, 0, 0)" || color === "transparent") {
      color = window.getComputedStyle(document.documentElement).getPropertyValue("--bg").trim();
    }
    return color || "#111111";
  }

  function renderCloudCanvas(page) {
    var cloud = page.querySelector(".tag-cloud-tags");
    if (!cloud || !cloud.classList.contains("is-packed")) return null;
    var width = cloud.clientWidth, height = cloud.clientHeight;
    if (!width || !height) return null;
    var scale = 2;
    while (scale > 1 && (width * scale > 12000 || height * scale > 12000)) scale /= 2;
    var canvas = document.createElement("canvas");
    canvas.width = Math.round(width * scale);
    canvas.height = Math.round(height * scale);
    var ctx = canvas.getContext("2d");
    if (!ctx) return null;
    ctx.scale(scale, scale);
    ctx.fillStyle = cloudBackground();
    ctx.fillRect(0, 0, width, height);
    var tags = cloud.querySelectorAll(".tag-cloud-tag");
    for (var i = 0; i < tags.length; i++) {
      var el = tags[i];
      var cs = window.getComputedStyle(el);
      var left = parseFloat(el.style.left), top = parseFloat(el.style.top);
      if (!isFinite(left) || !isFinite(top)) continue;
      var match = (el.style.transform || "").match(/rotate\(([-\d.]+)deg\)/);
      var angle = match ? Number(match[1]) : 0;
      var nameEl = el.querySelector(".tag-cloud-name");
      var text = nameEl ? nameEl.textContent : el.textContent;
      ctx.save();
      ctx.translate(left + el.offsetWidth / 2, top + el.offsetHeight / 2);
      ctx.rotate(angle * Math.PI / 180);
      ctx.font = cs.fontWeight + " " + cs.fontSize + " " + cs.fontFamily;
      if ("letterSpacing" in ctx) {
        ctx.letterSpacing = cs.letterSpacing === "normal" ? "0px" : cs.letterSpacing;
      }
      ctx.fillStyle = cs.color;
      ctx.textAlign = "left";
      ctx.textBaseline = "alphabetic";
      var metrics = ctx.measureText(text);
      var baseline = ((metrics.actualBoundingBoxAscent || 0) - (metrics.actualBoundingBoxDescent || 0)) / 2;
      ctx.fillText(text, -el.offsetWidth / 2, baseline);
      ctx.restore();
    }
    return canvas;
  }

  function ready() {
    var page = document.getElementById("tag-cloud-page");
    if (!page) return;
    setupCloudActions(page);
    arrange(false);
    if (document.fonts && document.fonts.status !== "loaded") {
      document.fonts.ready.then(function () { arrange(true); });
    }
    if (window.ResizeObserver) {
      var ro = new ResizeObserver(function (records) {
        var changed = [];
        for (var i = 0; i < records.length; i++) {
          var c = records[i].target;
          var old = state.get(c);
          if (!old || old.width !== c.clientWidth) changed.push(c);
        }
        if (!changed.length) return;
        arrange(false);
      });
      var containers = page.querySelectorAll(".tag-cloud-tags");
      for (var j = 0; j < containers.length; j++) ro.observe(containers[j]);
    }
  }

  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", ready);
  else ready();
})();
