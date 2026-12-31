// Read public cards as rendered by the official page. Never resolve or persist stream URLs.
(() => {
  if (
    window !== top ||
    location.hostname !== "china.nba.cn" ||
    location.pathname !== "/videos"
  )
    return;
  const cards = new Map();
  let attempts = 0,
    pages = 0,
    lastCount = 0;
  const timer = setInterval(() => {
    attempts++;
    const top = document.querySelector(".rotation_slider_content");
    function add(a, title, duration, image) {
      if (
        !a ||
        !title ||
        a.origin !== location.origin ||
        !/^\/article\/\d{16}$/.test(a.pathname)
      )
        return;
      cards.set(a.pathname, {
        Link: a.origin + a.pathname,
        Title: title.trim(),
        Duration: duration || "",
        Image: image || "",
      });
    }
    const feature = top?.querySelector(".info-text")?.innerText;
    if (feature?.includes("十佳球"))
      add(top.querySelector("a.info-btn"), feature);
    const list = document.querySelectorAll(".video-item");
    for (const el of list)
      add(
        el.querySelector("a.hot-a"),
        el.querySelector(".title")?.innerText,
        el.querySelector(".runtime")?.innerText,
        el.querySelector(".thumbnail")?.src,
      );
    if (list.length > lastCount && pages < 2) {
      lastCount = list.length;
      pages++;
      document.querySelector(".item-wrap.more")?.click();
    }
    if (
      (list.length >= 60 &&
        [...cards.values()].some((c) => c.Title.includes("十佳球"))) ||
      attempts >= 19
    ) {
      clearInterval(timer);
      const payload =
        "catalog:" + JSON.stringify([...cards.values()].slice(0, 80));
      if (window.webkit?.messageHandlers?.courtside)
        window.webkit.messageHandlers.courtside.postMessage(payload);
      else window.chrome?.webview?.postMessage(payload);
    }
  }, 250);
})();
