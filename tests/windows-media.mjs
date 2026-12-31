// Connect only to the ephemeral app profile on the CI worker. Never enable debugging in a release.
import { spawn } from "node:child_process";
import { setTimeout as delay } from "node:timers/promises";
import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
async function inspect(id, duration, port) {
  const child = spawn(
    "app/Courtside.exe",
    ["-clip", "https://v.qq.com/x/page/" + id + ".html"],
    {
      env: {
        ...process.env,
        WEBVIEW2_USER_DATA_FOLDER: mkdtempSync(join(tmpdir(), "court-")),
        WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS:
          "--remote-debugging-port=" + port,
      },
    },
  );
  let ws;
  try {
    let page;
    for (let i = 0; i < 35 && !page; i++) {
      await delay(1000);
      const pages = await fetch("http://127.0.0.1:" + port + "/json")
        .then((r) => r.json())
        .catch(() => []);
      if (i === 12)
        console.log(
          id,
          "targets",
          pages.map((p) => [p.type, p.url.split("?")[0].slice(0, 80)]),
          child.exitCode,
        );
      page = pages.find((p) =>
        p.url.startsWith("https://v.qq.com/txp/iframe/player.html?vid=" + id),
      );
    }
    if (!page) throw Error("No Tencent WebView");
    ws = new WebSocket(page.webSocketDebuggerUrl);
    await new Promise((resolve, reject) => {
      ws.onopen = resolve;
      ws.onerror = reject;
    });
    let seq = 0;
    function call(method, params) {
      return new Promise((resolve, reject) => {
        const n = ++seq;
        const timeout = setTimeout(() => reject(Error(method)), 8000);
        ws.onmessage = ({ data }) => {
          const msg = JSON.parse(data);
          if (msg.id === n) {
            clearTimeout(timeout);
            resolve(msg.result);
          }
        };
        ws.send(JSON.stringify({ id: n, method, params }));
      });
    }
    const evaluate = async (expression) =>
      (await call("Runtime.evaluate", { expression, returnByValue: true }))
        .result.value;
    await delay(5500);
    console.log(
      id,
      "H264 support",
      await evaluate(
        `document.createElement('video').canPlayType('video/mp4; codecs="avc1.42E01E"')`,
      ),
    );
    const pos = await evaluate(
      `(()=>{const b=document.querySelector('.txp_btn_play.play_btn_play');if(!b)return null;const r=b.getBoundingClientRect();return {x:r.x+r.width/2,y:r.y+r.height/2}})()`,
    );
    if (pos) {
      for (const type of ["mousePressed", "mouseReleased"])
        await call("Input.dispatchMouseEvent", {
          type,
          ...pos,
          button: "left",
          clickCount: 1,
        });
    }
    let first;
    for (let i = 0; i < 30; i++) {
      await delay(4000);
      const sample = await evaluate(
        `({text:document.body.innerText.slice(0,120),video:[...document.querySelectorAll('video')].map(v=>[v.duration,v.currentTime,v.getVideoPlaybackQuality().totalVideoFrames,v.error?.code])})`,
      );
      if (i % 4 === 0) console.log(id, sample);
      for (const [d, t, f] of sample.video) {
        if (Math.abs(d - duration) > 1 || !f) continue;
        first ??= [t, f];
        if (t > first[0] + 3 && f > first[1] + 30) {
          console.log(id, "verified", first, t, f);
          return;
        }
      }
    }
    throw Error("No verified frames " + id);
  } finally {
    ws?.close();
    child.kill();
  }
}
const results = await Promise.allSettled([
  inspect("w410399hddi", 227, 9521),
  inspect("n4103tj4pmd", 57, 9522),
  inspect("j4103bttfv8", 168, 9523),
]);
for (const r of results)
  if (r.status === "rejected") {
    console.error(r.reason);
    process.exitCode = 1;
  }
