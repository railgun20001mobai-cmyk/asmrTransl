/*
 * Bridge between the page and the Go backend.
 *
 * The page was written for QtWebEngine's QWebChannel: it expects an object
 * at window.vtBridge whose methods take a callback as their last argument
 * and whose two signals (messages, taskState) are connected with connect().
 * This file builds that object on top of the MyGo runtime (window.mygo),
 * so the page's own script runs unchanged.
 */
(function () {
  if (!window.mygo || typeof window.mygo.call !== "function") return;

  var listeners = { messages: [], taskState: [] };

  function report(err) {
    if (!err) return "{}";
    var msg = err.message || String(err);
    return JSON.stringify({ ok: false, error: msg });
  }

  function call(name, args) {
    var cb = null;
    if (args.length && typeof args[args.length - 1] === "function") cb = args.pop();
    var promise;
    try {
      promise = window.mygo.call("Bridge." + name.charAt(0).toUpperCase() + name.slice(1), ...args);
    } catch (err) {
      var payload = report(err);
      if (cb) cb(payload);
      return Promise.resolve(payload);
    }
    return Promise.resolve(promise).then(
      function (res) {
        var text = typeof res === "string" ? res : JSON.stringify(res == null ? {} : res);
        if (cb) cb(text);
        return text;
      },
      function (err) {
        var payload = report(err);
        if (cb) cb(payload);
        return payload;
      }
    );
  }

  var bridge = {
    messages: {
      connect: function (fn) { if (typeof fn === "function") listeners.messages.push(fn); }
    },
    taskState: {
      connect: function (fn) { if (typeof fn === "function") listeners.taskState.push(fn); }
    }
  };
  [
    "state", "applySettings", "setQueue", "startCore", "cancel", "startTool",
    "pickFiles", "pickDir", "openPath", "openExternal", "refreshModels",
    "clearCache", "testModel", "saveDictionaries"
  ].forEach(function (name) {
    bridge[name] = function () {
      return call(name, Array.prototype.slice.call(arguments));
    };
  });
  window.vtBridge = bridge;

  // Poll the Go side for queued messages and task-state changes, like the
  // Qt bridge's 180 ms timer did.
  var polling = false;
  function poll() {
    if (polling) return;
    polling = true;
    Promise.resolve()
      .then(function () { return window.mygo.call("Bridge.Poll"); })
      .then(function (raw) {
        if (!raw) return;
        var data = JSON.parse(raw);
        if (data.messages && data.messages.length) {
          var payload = JSON.stringify(data.messages);
          listeners.messages.forEach(function (fn) { try { fn(payload); } catch (_) {} });
        }
        if (data.taskState) {
          var state = JSON.stringify(data.taskState);
          listeners.taskState.forEach(function (fn) { try { fn(state); } catch (_) {} });
        }
      }, function () {})
      .then(function () { polling = false; });
  }
  setInterval(poll, 180);
  setTimeout(poll, 30);

  // Files dropped on the window arrive from MyGo with their full paths.
  try {
    window.mygo.on("mygo:file-drop", function (drop) {
      var paths = (drop && drop.paths) || [];
      if (!paths.length) return;
      if (typeof window.vtAddPaths === "function") window.vtAddPaths(paths);
    });
  } catch (_) {}

  // The original window was drawn by Qt, which rounds the display's scale
  // factor to a whole number (175% is drawn as 200%). Ask the backend for
  // the same factor so text, icons and controls come out the same size.
  var appliedZoom = 1;
  function syncZoom() {
    // Page zoom multiplies the reported pixel ratio, so take the display's
    // own ratio back out before deciding what the page should ask for.
    var dpr = (window.devicePixelRatio || 1) / appliedZoom;
    if (dpr <= 0) return;
    var z = Math.round(dpr) / dpr;
    if (Math.abs(z - appliedZoom) < 0.001) return;
    appliedZoom = z;
    Promise.resolve(window.mygo.call("Bridge.PageZoom", z)).catch(function () {});
  }
  syncZoom();
  window.addEventListener("resize", syncZoom);
  try {
    var watchDpr = function () {
      var mq = window.matchMedia("(resolution: " + (window.devicePixelRatio || 1) + "dppx)");
      var onChange = function () {
        if (mq.removeEventListener) mq.removeEventListener("change", onChange);
        syncZoom();
        watchDpr();
      };
      if (mq.addEventListener) mq.addEventListener("change", onChange);
    };
    watchDpr();
  } catch (_) {}

  window.dispatchEvent(new Event("vtbridge-ready"));
})();
