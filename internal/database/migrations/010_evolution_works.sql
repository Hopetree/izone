CREATE TABLE IF NOT EXISTS evolution_works (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    work_date TEXT NOT NULL,
    platform TEXT NOT NULL DEFAULT '',
    model TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    event_title TEXT NOT NULL DEFAULT '',
    event_date TEXT NOT NULL DEFAULT '',
    artifact_filename TEXT NOT NULL DEFAULT '',
    artifact_html TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_evolution_works_date ON evolution_works(work_date DESC, id DESC);

INSERT INTO evolution_works(title, work_date, platform, model, description, event_title, event_date, artifact_filename, artifact_html, created_at, updated_at) VALUES ('鹈鹕骑自行车', '2026-12-15', 'ZCode', 'deepseek-v4.1-flash', '首屏为铺满视口的鹈鹕骑自行车 SVG 动画，下方为制作信息说明区；单文件、零外部依赖。', 'DeepSeek 发布 V4.1-Flash-1214', '2026-12-14', 'pelican-riding-bicycle-2026-12-15-deepseek-v4.1-flash.html', '<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>鹈鹕骑自行车</title>
<style>
  :root {
    --ink: #0a252d;
    --ink-soft: #0e3039;
    --cream: #f8e8ce;
    --cream-dim: #d8d5c2;
    --sage: #b6c9c0;
    --coral: #f26a4e;
    --gold: #f4b63f;
  }

  * { box-sizing: border-box; }

  html {
    background: var(--ink);
  }

  body {
    margin: 0;
    padding: 0;
    background: var(--ink);
    color: var(--cream);
    font-family: system-ui, -apple-system, "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", sans-serif;
    -webkit-font-smoothing: antialiased;
    text-rendering: optimizeLegibility;
    overflow-x: hidden;
  }

  ::selection {
    background: var(--coral);
    color: var(--ink);
  }

  .scene {
    display: block;
    width: 100vw;
    height: 100vh;
    overflow: hidden;
    background: var(--ink);
  }

  .cloud-drift {
    animation: cloudDrift var(--dur, 16s) ease-in-out infinite alternate;
  }

  @keyframes cloudDrift {
    from { transform: translateX(-22px); }
    to { transform: translateX(22px); }
  }

  .gull-bob {
    animation: gullBob var(--dur, 4s) ease-in-out infinite alternate;
  }

  @keyframes gullBob {
    from { transform: translateY(-5px); }
    to { transform: translateY(5px); }
  }

  .sail-bob {
    animation: sailBob var(--dur, 5s) ease-in-out infinite alternate;
  }

  @keyframes sailBob {
    from { transform: translateY(-4px); }
    to { transform: translateY(4px); }
  }

  .beam {
    animation: beamPulse 5.5s ease-in-out infinite;
  }

  @keyframes beamPulse {
    0%, 100% { opacity: .35; }
    50% { opacity: .9; }
  }

  .eyelid {
    animation: blink 5.8s infinite;
  }

  @keyframes blink {
    0%, 93%, 100% { opacity: 0; }
    95.5%, 96.5% { opacity: 1; }
  }

  .story {
    position: relative;
    padding: clamp(64px, 9vw, 128px) clamp(22px, 6vw, 88px) 56px;
    background:
      radial-gradient(1100px 480px at 88% 0%, rgba(242, 106, 78, .11), transparent 68%),
      linear-gradient(180deg, #0a252d 0%, #0c2a33 44%, #0a252d 100%);
  }

  .story-inner {
    max-width: 1080px;
    margin: 0 auto;
  }

  .intro {
    padding-bottom: clamp(48px, 7vw, 88px);
    border-bottom: 1px solid rgba(248, 232, 206, .16);
  }

  h1 {
    margin: 0 0 clamp(22px, 3vw, 34px);
    color: var(--cream);
    font-size: clamp(2.85rem, 8.4vw, 7.2rem);
    font-weight: 800;
    line-height: .95;
    letter-spacing: -.055em;
  }

  .lede {
    max-width: 35em;
    margin: 0;
    color: var(--cream-dim);
    font-size: clamp(1.05rem, 1.65vw, 1.4rem);
    line-height: 1.85;
  }

  .meta {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    margin: 0;
    padding: 0;
    border-bottom: 1px solid rgba(248, 232, 206, .16);
  }

  .meta > div {
    min-width: 0;
    padding: 28px 24px 30px 0;
  }

  .meta > div + div {
    padding-left: 24px;
    border-left: 1px solid rgba(248, 232, 206, .16);
  }

  .meta dt {
    margin: 0 0 10px;
    color: var(--gold);
    font-size: .8rem;
    font-weight: 600;
    letter-spacing: .08em;
  }

  .meta dd {
    margin: 0;
    color: var(--cream);
    font-size: 1.08rem;
    font-weight: 600;
    line-height: 1.55;
    overflow-wrap: anywhere;
  }

  .notes {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: clamp(28px, 4vw, 56px);
    padding-top: clamp(48px, 6vw, 76px);
  }

  .notes section {
    padding-top: 20px;
    border-top: 2px solid rgba(242, 106, 78, .78);
  }

  .notes h2 {
    margin: 0 0 14px;
    color: var(--coral);
    font-size: 1.08rem;
    font-weight: 700;
    letter-spacing: .01em;
  }

  .notes p {
    margin: 0;
    color: var(--sage);
    font-size: .98rem;
    line-height: 1.9;
  }

  .colophon {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 12px 24px;
    margin-top: clamp(56px, 8vw, 96px);
    padding-top: 22px;
    border-top: 1px solid rgba(248, 232, 206, .16);
    color: rgba(248, 232, 206, .55);
    font-size: .82rem;
    letter-spacing: .04em;
  }

  @media (max-width: 900px) {
    .meta {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }

    .meta > div:nth-child(3) {
      padding-left: 0;
      border-left: 0;
    }

    .meta > div:nth-child(n+3) {
      border-top: 1px solid rgba(248, 232, 206, .16);
    }
  }

  @media (max-width: 820px) {
    .notes {
      grid-template-columns: 1fr;
      gap: 32px;
    }
  }

  @media (max-width: 620px) {
    .meta {
      grid-template-columns: 1fr;
    }

    .meta > div,
    .meta > div + div {
      padding: 22px 0 24px;
      border-left: 0;
    }

    .meta > div + div {
      border-top: 1px solid rgba(248, 232, 206, .16);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    *, *::before, *::after {
      animation-duration: .001ms !important;
      animation-iteration-count: 1 !important;
    }
  }
</style>
</head>
<body>

<svg id="scene" class="scene" viewBox="0 0 1600 900" preserveAspectRatio="xMidYMid slice" role="img" aria-labelledby="scene-title scene-desc">
    <title id="scene-title">鹈鹕骑自行车</title>
    <desc id="scene-desc">黄昏的海边公路上，一只围着珊瑚色围巾的鹈鹕骑着朱红色自行车，车篮里装着一条鱼。</desc>

    <defs>
      <linearGradient id="skyGrad" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0" stop-color="#efa37e"/>
        <stop offset=".38" stop-color="#f8c49a"/>
        <stop offset=".7" stop-color="#fbe3be"/>
        <stop offset="1" stop-color="#f4c99c"/>
      </linearGradient>

      <radialGradient id="sunGlow" cx=".5" cy=".5" r=".5">
        <stop offset="0" stop-color="#fff6d8" stop-opacity=".98"/>
        <stop offset=".32" stop-color="#ffd98c" stop-opacity=".52"/>
        <stop offset="1" stop-color="#ffb45f" stop-opacity="0"/>
      </radialGradient>

      <radialGradient id="sunDisc" cx=".4" cy=".36" r=".7">
        <stop offset="0" stop-color="#fffceb"/>
        <stop offset=".55" stop-color="#ffe08c"/>
        <stop offset="1" stop-color="#f9af55"/>
      </radialGradient>

      <linearGradient id="oceanGrad" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0" stop-color="#63b4ae"/>
        <stop offset=".42" stop-color="#2f858e"/>
        <stop offset="1" stop-color="#165361"/>
      </linearGradient>

      <linearGradient id="roadGrad" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0" stop-color="#16424c"/>
        <stop offset=".55" stop-color="#0e3039"/>
        <stop offset="1" stop-color="#0a252d"/>
      </linearGradient>

      <linearGradient id="featherGrad" x1="0" y1="0" x2=".8" y2="1">
        <stop offset="0" stop-color="#fffdf4"/>
        <stop offset=".55" stop-color="#fbf0d8"/>
        <stop offset="1" stop-color="#ecd0a1"/>
      </linearGradient>

      <linearGradient id="beakGrad" x1="0" y1="0" x2="1" y2=".4">
        <stop offset="0" stop-color="#ffd166"/>
        <stop offset=".55" stop-color="#ffb03a"/>
        <stop offset="1" stop-color="#f08a2e"/>
      </linearGradient>

      <linearGradient id="pouchGrad" x1=".1" y1="0" x2=".8" y2="1">
        <stop offset="0" stop-color="#ffe09a"/>
        <stop offset=".55" stop-color="#ffc067"/>
        <stop offset="1" stop-color="#ef8e3a"/>
      </linearGradient>

      <linearGradient id="frameGrad" gradientUnits="userSpaceOnUse" x1="715" y1="592" x2="955" y2="704">
        <stop offset="0" stop-color="#f47458"/>
        <stop offset="1" stop-color="#c73e2f"/>
      </linearGradient>

      <linearGradient id="scarfGrad" x1="0" y1="0" x2="1" y2="0">
        <stop offset="0" stop-color="#d94432"/>
        <stop offset=".55" stop-color="#f56b4f"/>
        <stop offset="1" stop-color="#ff8a63"/>
      </linearGradient>

      <linearGradient id="basketGrad" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0" stop-color="#e9b56d"/>
        <stop offset="1" stop-color="#b87a3c"/>
      </linearGradient>

      <linearGradient id="fishGrad" x1="0" y1="0" x2="1" y2="1">
        <stop offset="0" stop-color="#e8f7f4"/>
        <stop offset=".5" stop-color="#8fc9d2"/>
        <stop offset="1" stop-color="#3b8095"/>
      </linearGradient>

      <linearGradient id="beamGrad" x1="0" y1="0" x2="1" y2="0">
        <stop offset="0" stop-color="#fff1b8" stop-opacity=".34"/>
        <stop offset="1" stop-color="#fff1b8" stop-opacity="0"/>
      </linearGradient>

      <pattern id="wavePattern" width="180" height="54" patternUnits="userSpaceOnUse">
        <path d="M0 28 Q22 16 45 28 T90 28 T135 28 T180 28" fill="none" stroke="#bfe8df" stroke-width="3" stroke-linecap="round" opacity=".34"/>
        <animateTransform attributeName="patternTransform" type="translate" from="0 0" to="-180 0" dur="8s" repeatCount="indefinite"/>
      </pattern>

      <pattern id="wavePattern2" width="224" height="64" patternUnits="userSpaceOnUse">
        <path d="M0 34 Q28 20 56 34 T112 34 T168 34 T224 34" fill="none" stroke="#d6f2e8" stroke-width="2.2" stroke-linecap="round" opacity=".28"/>
        <animateTransform attributeName="patternTransform" type="translate" from="0 0" to="224 0" dur="13s" repeatCount="indefinite"/>
      </pattern>

      <clipPath id="basketClip">
        <path d="M1016 540 L1102 535 L1092 614 L1028 621 Z"/>
      </clipPath>

      <g id="cloudShape">
        <path d="M0 42 C0 24 16 12 36 15 C44 -4 72 -9 87 11 C108 2 132 15 130 35 C148 37 159 51 151 64 L12 64 C0 60 -6 51 0 42 Z" fill="#fff4df"/>
        <path d="M28 50 C42 42 58 42 72 48 M78 42 C92 36 108 38 120 46" fill="none" stroke="#ffffff" stroke-width="3" stroke-linecap="round" opacity=".5"/>
      </g>

      <g id="gullShape">
        <path d="M0 0 Q9 -9 18 0 Q27 -9 36 0" fill="none" stroke="#5a4a43" stroke-width="3" stroke-linecap="round"/>
      </g>

      <path id="frameLines" d="M790 600 L715 688 M835 704 L715 688 M790 600 L835 704 M790 600 L972 592 M984 642 L835 704 M984 642 L955 688 M972 592 L984 642"/>
    </defs>

    <!-- sky -->
    <rect width="1600" height="900" fill="url(#skyGrad)"/>

    <g id="sunSystem">
      <circle cx="1228" cy="218" r="245" fill="url(#sunGlow)">
        <animate attributeName="r" values="235;258;235" dur="7s" repeatCount="indefinite"/>
        <animate attributeName="opacity" values=".85;1;.85" dur="7s" repeatCount="indefinite"/>
      </circle>
      <circle cx="1228" cy="218" r="76" fill="url(#sunDisc)"/>
      <circle cx="1228" cy="218" r="104" fill="none" stroke="#fff2c6" stroke-width="2" stroke-dasharray="2 13" opacity=".42">
        <animateTransform attributeName="transform" type="rotate" from="0 1228 218" to="360 1228 218" dur="36s" repeatCount="indefinite"/>
      </circle>
    </g>

    <!-- clouds -->
    <g transform="translate(128 126) scale(1.15)" opacity=".56">
      <g class="cloud-drift" style="--dur:17s"><use href="#cloudShape"/></g>
    </g>
    <g id="cloudPortrait" transform="translate(520 84) scale(.76)" opacity=".44">
      <g class="cloud-drift" style="--dur:13s"><use href="#cloudShape"/></g>
    </g>
    <g transform="translate(872 150) scale(.62)" opacity=".36">
      <g class="cloud-drift" style="--dur:19s"><use href="#cloudShape"/></g>
    </g>
    <g transform="translate(1090 92) scale(.9)" opacity=".5">
      <g class="cloud-drift" style="--dur:15s"><use href="#cloudShape"/></g>
    </g>
    <g transform="translate(1410 152) scale(.7)" opacity=".4">
      <g class="cloud-drift" style="--dur:21s"><use href="#cloudShape"/></g>
    </g>

    <!-- distant gulls -->
    <g transform="translate(356 238) scale(.9)" opacity=".55">
      <g class="gull-bob" style="--dur:4.2s"><use href="#gullShape"/></g>
    </g>
    <g transform="translate(410 214) scale(.62)" opacity=".48">
      <g class="gull-bob" style="--dur:3.6s"><use href="#gullShape"/></g>
    </g>
    <g transform="translate(652 256) scale(.72)" opacity=".42">
      <g class="gull-bob" style="--dur:5.1s"><use href="#gullShape"/></g>
    </g>
    <g transform="translate(1168 166) scale(.68)" opacity=".4">
      <g class="gull-bob" style="--dur:4.7s"><use href="#gullShape"/></g>
    </g>

    <!-- ocean -->
    <rect x="0" y="438" width="1600" height="252" fill="url(#oceanGrad)"/>
    <rect x="0" y="438" width="1600" height="252" fill="url(#wavePattern)" opacity=".58"/>
    <rect x="0" y="438" width="1600" height="252" fill="url(#wavePattern2)" opacity=".34"/>
    <rect x="0" y="438" width="1600" height="2" fill="#ffe3b3" opacity=".36"/>

    <!-- sun reflection -->
    <g fill="#ffd486">
      <rect x="1197" y="451" width="62" height="4" rx="2" opacity=".55">
        <animate attributeName="opacity" values=".22;.82;.22" dur="3.2s" begin="0s" repeatCount="indefinite"/>
      </rect>
      <rect x="1180" y="465" width="96" height="5" rx="2.5" opacity=".5">
        <animate attributeName="opacity" values=".18;.72;.18" dur="3.7s" begin=".5s" repeatCount="indefinite"/>
      </rect>
      <rect x="1204" y="481" width="48" height="4" rx="2" opacity=".48">
        <animate attributeName="opacity" values=".25;.85;.25" dur="2.9s" begin="1s" repeatCount="indefinite"/>
      </rect>
      <rect x="1184" y="498" width="88" height="4" rx="2" opacity=".42">
        <animate attributeName="opacity" values=".16;.66;.16" dur="4.1s" begin=".2s" repeatCount="indefinite"/>
      </rect>
      <rect x="1212" y="516" width="32" height="4" rx="2" opacity=".38">
        <animate attributeName="opacity" values=".2;.72;.2" dur="3.5s" begin="1.4s" repeatCount="indefinite"/>
      </rect>
      <rect x="1190" y="536" width="76" height="3.5" rx="1.75" opacity=".3">
        <animate attributeName="opacity" values=".12;.52;.12" dur="4.4s" begin=".8s" repeatCount="indefinite"/>
      </rect>
    </g>

    <!-- distant headlands -->
    <path d="M0 438 L0 366 C62 352 120 388 190 398 C240 404 282 420 330 438 Z" fill="#2e6a70" opacity=".78"/>
    <path d="M0 438 L0 398 C80 388 150 410 230 424 C270 430 300 436 322 438 Z" fill="#245a62" opacity=".62"/>
    <path d="M1268 438 C1320 405 1390 396 1450 385 C1500 376 1560 390 1600 372 L1600 438 Z" fill="#2d6b71" opacity=".78"/>
    <path d="M1370 438 C1420 420 1490 414 1550 404 C1570 400 1586 394 1600 388 L1600 438 Z" fill="#245a62" opacity=".56"/>

    <!-- lighthouse -->
    <g>
      <path d="M1486 384 L1524 273 L1600 298 L1600 350 Z" fill="url(#beamGrad)" class="beam"/>
      <path d="M1441 392 L1448 318 L1462 318 L1469 392 Z" fill="#f7e4c4" stroke="#8c5a40" stroke-width="3" stroke-linejoin="round"/>
      <path d="M1446 355 L1464 355 L1467 376 L1444 376 Z" fill="#d9563e"/>
      <path d="M1443 386 L1468 386 L1469 392 L1441 392 Z" fill="#c94a36"/>
      <rect x="1444" y="311" width="22" height="7" rx="2" fill="#1d4a52"/>
      <rect x="1448" y="297" width="14" height="15" rx="1" fill="#ffe6a0" stroke="#8c5a40" stroke-width="2.5"/>
      <path d="M1444 297 L1455 284 L1466 297 Z" fill="#d9563e" stroke="#8c5a40" stroke-width="2.5" stroke-linejoin="round"/>
      <circle cx="1455" cy="305" r="3" fill="#fff9dc"/>
      <circle cx="1455" cy="340" r="2.6" fill="#314e52"/>
      <path d="M1432 392 L1480 392" stroke="#6f4a35" stroke-width="4" stroke-linecap="round" opacity=".7"/>
    </g>

    <!-- sailboats -->
    <g transform="translate(292 472)" opacity=".92">
      <g class="sail-bob" style="--dur:5.2s">
        <path d="M0 22 L52 22 L43 33 L9 33 Z" fill="#173f48"/>
        <path d="M24 20 L24 -36" stroke="#4f3a30" stroke-width="3" stroke-linecap="round"/>
        <path d="M26 -32 L52 17 L26 17 Z" fill="#f8e6c8" opacity=".92"/>
        <path d="M22 -25 L6 17 L22 17 Z" fill="#f3d3a2" opacity=".8"/>
        <path d="M-8 38 C12 34 42 34 62 38" fill="none" stroke="#d6f2e8" stroke-width="2" stroke-linecap="round" opacity=".35"/>
      </g>
    </g>
    <g transform="translate(1124 456) scale(.76)" opacity=".78">
      <g class="sail-bob" style="--dur:6.4s">
        <path d="M0 22 L52 22 L43 33 L9 33 Z" fill="#173f48"/>
        <path d="M24 20 L24 -36" stroke="#4f3a30" stroke-width="3" stroke-linecap="round"/>
        <path d="M26 -32 L52 17 L26 17 Z" fill="#f8e6c8" opacity=".92"/>
        <path d="M22 -25 L6 17 L22 17 Z" fill="#f3d3a2" opacity=".8"/>
        <path d="M-8 38 C12 34 42 34 62 38" fill="none" stroke="#d6f2e8" stroke-width="2" stroke-linecap="round" opacity=".35"/>
      </g>
    </g>

    <!-- seawall -->
    <rect x="0" y="646" width="1600" height="44" fill="#e8b377"/>
    <rect x="0" y="646" width="1600" height="5" fill="#ffdaa6" opacity=".72"/>
    <rect x="0" y="684" width="1600" height="6" fill="#b67d4a" opacity=".55"/>
    <g stroke="#b67d4a" stroke-width="2" opacity=".4">
      <path d="M120 652 V684 M300 652 V684 M480 652 V684 M660 652 V684 M840 652 V684 M1020 652 V684 M1200 652 V684 M1380 652 V684 M1560 652 V684"/>
    </g>

    <!-- road -->
    <rect x="0" y="690" width="1600" height="210" fill="url(#roadGrad)"/>
    <rect x="0" y="690" width="1600" height="3" fill="#f2c27d" opacity=".55"/>
    <g id="roadDashes" fill="#f2c27d" opacity=".32">
      <rect x="-120" y="846" width="70" height="8" rx="4"/>
      <rect x="0" y="846" width="70" height="8" rx="4"/>
      <rect x="120" y="846" width="70" height="8" rx="4"/>
      <rect x="240" y="846" width="70" height="8" rx="4"/>
      <rect x="360" y="846" width="70" height="8" rx="4"/>
      <rect x="480" y="846" width="70" height="8" rx="4"/>
      <rect x="600" y="846" width="70" height="8" rx="4"/>
      <rect x="720" y="846" width="70" height="8" rx="4"/>
      <rect x="840" y="846" width="70" height="8" rx="4"/>
      <rect x="960" y="846" width="70" height="8" rx="4"/>
      <rect x="1080" y="846" width="70" height="8" rx="4"/>
      <rect x="1200" y="846" width="70" height="8" rx="4"/>
      <rect x="1320" y="846" width="70" height="8" rx="4"/>
      <rect x="1440" y="846" width="70" height="8" rx="4"/>
      <rect x="1560" y="846" width="70" height="8" rx="4"/>
      <rect x="1680" y="846" width="70" height="8" rx="4"/>
    </g>

    <!-- pelican and bicycle -->
    <g id="cyclist">
      <ellipse cx="846" cy="784" rx="212" ry="16" fill="#071b22" opacity=".38"/>

      <!-- dust puffs -->
      <g transform="translate(640 770)">
        <g>
          <animateTransform attributeName="transform" type="translate" values="0 0;-58 -10" dur="1.5s" begin="0s" repeatCount="indefinite"/>
          <g>
            <animateTransform attributeName="transform" type="scale" values=".45;1.45" dur="1.5s" begin="0s" repeatCount="indefinite"/>
            <circle r="10" fill="#f7d9b0">
              <animate attributeName="opacity" values="0;.36;0" keyTimes="0;.2;1" dur="1.5s" begin="0s" repeatCount="indefinite"/>
            </circle>
          </g>
        </g>
        <g transform="translate(-12 12)">
          <animateTransform attributeName="transform" type="translate" values="-12 12;-76 4" dur="1.5s" begin=".5s" repeatCount="indefinite"/>
          <g>
            <animateTransform attributeName="transform" type="scale" values=".4;1.25" dur="1.5s" begin=".5s" repeatCount="indefinite"/>
            <circle r="8" fill="#f7d9b0">
              <animate attributeName="opacity" values="0;.3;0" keyTimes="0;.2;1" dur="1.5s" begin=".5s" repeatCount="indefinite"/>
            </circle>
          </g>
        </g>
        <g transform="translate(8 18)">
          <animateTransform attributeName="transform" type="translate" values="8 18;-46 14" dur="1.5s" begin="1s" repeatCount="indefinite"/>
          <g>
            <animateTransform attributeName="transform" type="scale" values=".35;1.15" dur="1.5s" begin="1s" repeatCount="indefinite"/>
            <circle r="7" fill="#f7d9b0">
              <animate attributeName="opacity" values="0;.28;0" keyTimes="0;.2;1" dur="1.5s" begin="1s" repeatCount="indefinite"/>
            </circle>
          </g>
        </g>
      </g>

      <!-- speed lines -->
      <g fill="none" stroke="#f8e8ce" stroke-width="3.5" stroke-linecap="round">
        <path d="M498 622 L616 622" opacity=".38">
          <animateTransform attributeName="transform" type="translate" values="60 0;-120 0" dur="1.15s" begin="0s" repeatCount="indefinite"/>
          <animate attributeName="opacity" values="0;.38;0" keyTimes="0;.25;1" dur="1.15s" begin="0s" repeatCount="indefinite"/>
        </path>
        <path d="M532 704 L642 704" opacity=".3">
          <animateTransform attributeName="transform" type="translate" values="70 0;-130 0" dur="1.4s" begin=".3s" repeatCount="indefinite"/>
          <animate attributeName="opacity" values="0;.3;0" keyTimes="0;.25;1" dur="1.4s" begin=".3s" repeatCount="indefinite"/>
        </path>
        <path d="M474 742 L596 742" opacity=".26">
          <animateTransform attributeName="transform" type="translate" values="50 0;-110 0" dur="1.7s" begin=".7s" repeatCount="indefinite"/>
          <animate attributeName="opacity" values="0;.26;0" keyTimes="0;.25;1" dur="1.7s" begin=".7s" repeatCount="indefinite"/>
        </path>
      </g>

      <!-- wheels -->
      <g transform="translate(715 688)">
        <circle r="86" fill="none" stroke="#122a30" stroke-width="13"/>
        <circle r="86" fill="none" stroke="#f6e4c4" stroke-width="2.5" stroke-dasharray="3 11" opacity=".5"/>
        <g id="rearSpin">
          <circle r="75" fill="none" stroke="#f5d8ab" stroke-width="4"/>
          <g stroke="#f4d8ad" stroke-width="2.2" opacity=".82">
            <line x1="0" y1="-72" x2="0" y2="72"/>
            <line x1="0" y1="-72" x2="0" y2="72" transform="rotate(30)"/>
            <line x1="0" y1="-72" x2="0" y2="72" transform="rotate(60)"/>
            <line x1="0" y1="-72" x2="0" y2="72" transform="rotate(90)"/>
            <line x1="0" y1="-72" x2="0" y2="72" transform="rotate(120)"/>
            <line x1="0" y1="-72" x2="0" y2="72" transform="rotate(150)"/>
          </g>
          <rect x="-5" y="-58" width="10" height="17" rx="4" fill="#f6b646"/>
          <circle r="9" fill="#e65842"/>
          <circle r="4" fill="#fbe9cb"/>
        </g>
      </g>

      <g transform="translate(955 688)">
        <circle r="86" fill="none" stroke="#122a30" stroke-width="13"/>
        <circle r="86" fill="none" stroke="#f6e4c4" stroke-width="2.5" stroke-dasharray="3 11" opacity=".5"/>
        <g id="frontSpin">
          <circle r="75" fill="none" stroke="#f5d8ab" stroke-width="4"/>
          <g stroke="#f4d8ad" stroke-width="2.2" opacity=".82">
            <line x1="0" y1="-72" x2="0" y2="72"/>
            <line x1="0" y1="-72" x2="0" y2="72" transform="rotate(30)"/>
            <line x1="0" y1="-72" x2="0" y2="72" transform="rotate(60)"/>
            <line x1="0" y1="-72" x2="0" y2="72" transform="rotate(90)"/>
            <line x1="0" y1="-72" x2="0" y2="72" transform="rotate(120)"/>
            <line x1="0" y1="-72" x2="0" y2="72" transform="rotate(150)"/>
          </g>
          <rect x="-5" y="-58" width="10" height="17" rx="4" fill="#f6b646"/>
          <circle r="9" fill="#e65842"/>
          <circle r="4" fill="#fbe9cb"/>
        </g>
      </g>

      <!-- fenders -->
      <path d="M628 640 A98 98 0 0 1 802 640" fill="none" stroke="#7c2b22" stroke-width="12" stroke-linecap="round"/>
      <path d="M628 640 A98 98 0 0 1 802 640" fill="none" stroke="#e45640" stroke-width="7" stroke-linecap="round"/>
      <path d="M868 640 A98 98 0 0 1 1042 640" fill="none" stroke="#7c2b22" stroke-width="12" stroke-linecap="round"/>
      <path d="M868 640 A98 98 0 0 1 1042 640" fill="none" stroke="#e45640" stroke-width="7" stroke-linecap="round"/>

      <!-- far leg, crank and pedal -->
      <line id="crankFarLine" x1="835" y1="704" x2="795" y2="704" stroke="#142f35" stroke-width="7" stroke-linecap="round"/>
      <g id="pedalFarG">
        <rect x="-17" y="-5" width="34" height="10" rx="4" fill="#0c242a" stroke="#081a1f" stroke-width="2"/>
      </g>
      <g id="footFarG">
        <path d="M-10 -9 C2 -15 22 -11 36 -2 C26 7 8 9 -8 6 Z" fill="#c8762c" stroke="#703510" stroke-width="2.5" stroke-linejoin="round"/>
        <path d="M4 -2 L25 2 M2 3 L20 5" fill="none" stroke="#8f4b1b" stroke-width="2" stroke-linecap="round" opacity=".8"/>
      </g>
      <g id="legFar">
        <path id="legFarOutline" fill="none" stroke="#6f3410" stroke-width="19" stroke-linecap="round" stroke-linejoin="round"/>
        <path id="legFarInner" fill="none" stroke="#c8762c" stroke-width="12" stroke-linecap="round" stroke-linejoin="round"/>
      </g>

      <!-- frame -->
      <use href="#frameLines" fill="none" stroke="#7c2b22" stroke-width="15" stroke-linecap="round" stroke-linejoin="round"/>
      <use href="#frameLines" fill="none" stroke="url(#frameGrad)" stroke-width="10" stroke-linecap="round" stroke-linejoin="round"/>

      <!-- chain and drivetrain -->
      <path id="chainPath" d="M835 680 L715 676 M835 728 L715 700" fill="none" stroke="#0a2026" stroke-width="4" stroke-linecap="round" stroke-dasharray="6 5"/>
      <circle cx="715" cy="688" r="11" fill="#16343a" stroke="#f4d8ad" stroke-width="2.5"/>
      <g transform="translate(835 704)">
        <g id="chainringSpin">
          <circle r="25" fill="#17363c" stroke="#f4d8ad" stroke-width="3.5"/>
          <g fill="#0e282e">
            <circle cx="14" cy="0" r="4.5"/>
            <circle cx="4.3" cy="13.3" r="4.5"/>
            <circle cx="-11.3" cy="8.2" r="4.5"/>
            <circle cx="-11.3" cy="-8.2" r="4.5"/>
            <circle cx="4.3" cy="-13.3" r="4.5"/>
          </g>
          <circle r="7" fill="#e65842"/>
        </g>
        <circle r="4" fill="#fbe9cb"/>
      </g>

      <!-- near crank -->
      <line id="crankNearOutline" x1="835" y1="704" x2="875" y2="704" stroke="#7c2b22" stroke-width="12" stroke-linecap="round"/>
      <line id="crankNearInner" x1="835" y1="704" x2="875" y2="704" stroke="#f4d8ad" stroke-width="7" stroke-linecap="round"/>

      <!-- near leg -->
      <g id="legNear">
        <path id="legNearOutline" fill="none" stroke="#8b4719" stroke-width="20" stroke-linecap="round" stroke-linejoin="round"/>
        <path id="legNearInner" fill="none" stroke="#f5a444" stroke-width="13" stroke-linecap="round" stroke-linejoin="round"/>
      </g>
      <g id="pedalNearG">
        <rect x="-17" y="-5" width="34" height="10" rx="4" fill="#102a30" stroke="#081a1f" stroke-width="2"/>
      </g>
      <g id="footNearG">
        <path d="M-10 -9 C2 -15 22 -11 36 -2 C26 7 8 9 -8 6 Z" fill="#f39a3c" stroke="#8b4719" stroke-width="2.6" stroke-linejoin="round"/>
        <path d="M4 -2 L25 2 M2 3 L20 5" fill="none" stroke="#b9601f" stroke-width="2.1" stroke-linecap="round" opacity=".85"/>
      </g>

      <!-- saddle -->
      <path d="M742 598 C754 588 776 586 800 591 L824 599 C832 604 828 613 817 614 L760 611 C744 611 735 604 742 598 Z" fill="#18343a" stroke="#0c2126" stroke-width="3" stroke-linejoin="round"/>
      <path d="M754 598 C770 592 792 593 810 599" fill="none" stroke="#f2c47f" stroke-width="2.5" stroke-linecap="round" opacity=".55"/>

      <!-- rider -->
      <g id="rider">
        <!-- tail feathers -->
        <g fill="url(#featherGrad)" stroke="#6b4a32" stroke-width="4" stroke-linejoin="round">
          <path d="M730 500 C700 486 668 484 640 496 C664 504 688 514 716 524 Z"/>
          <path d="M724 520 C694 520 664 528 642 544 C668 546 696 544 722 538 Z"/>
          <path d="M732 482 C708 462 682 452 654 452 C674 468 696 484 720 500 Z"/>
        </g>

        <!-- far wing -->
        <g>
          <animateTransform attributeName="transform" type="rotate" values="-3 838 472;3 838 472;-3 838 472" dur="1.9s" repeatCount="indefinite"/>
          <path d="M835 462 C814 430 786 402 748 382 C770 408 778 434 786 458 C804 472 824 480 846 486 Z" fill="#efd3a5" stroke="#6b4a32" stroke-width="4" stroke-linejoin="round"/>
          <path d="M804 424 C800 440 804 456 812 470 M786 409 C783 428 788 448 797 466" fill="none" stroke="#b78a58" stroke-width="2.5" stroke-linecap="round" opacity=".7"/>
        </g>

        <!-- body -->
        <ellipse cx="818" cy="505" rx="124" ry="92" transform="rotate(-11 818 505)" fill="url(#featherGrad)" stroke="#6b4a32" stroke-width="4.5"/>
        <ellipse cx="838" cy="536" rx="84" ry="48" transform="rotate(-8 838 536)" fill="#ebcb9c" opacity=".5"/>
        <g fill="none" stroke="#c29a6a" stroke-width="3" stroke-linecap="round" opacity=".55">
          <path d="M760 492 C774 500 790 500 804 492"/>
          <path d="M776 516 C790 524 806 524 820 516"/>
          <path d="M800 540 C814 548 830 548 844 540"/>
        </g>

        <!-- neck -->
        <path d="M894 466 C908 426 926 394 956 372" fill="none" stroke="#6b4a32" stroke-width="58" stroke-linecap="round"/>
        <path d="M894 466 C908 426 926 394 956 372" fill="none" stroke="url(#featherGrad)" stroke-width="49" stroke-linecap="round"/>

        <!-- crest -->
        <g fill="#fbf0d8" stroke="#6b4a32" stroke-width="4" stroke-linejoin="round">
          <path d="M934 336 C914 322 894 316 876 320 C890 330 906 342 924 354 Z"/>
          <path d="M928 352 C906 342 884 340 866 346 C884 354 902 364 920 374 Z"/>
          <path d="M942 326 C926 306 906 294 886 292 C900 308 916 322 932 338 Z"/>
        </g>

        <!-- head -->
        <circle cx="966" cy="360" r="44" fill="url(#featherGrad)" stroke="#6b4a32" stroke-width="4.5"/>

        <!-- eye -->
        <g>
          <circle cx="986" cy="350" r="10" fill="#f8d46b" stroke="#4b3428" stroke-width="2.5"/>
          <circle cx="989" cy="350" r="4.2" fill="#1a2327"/>
          <circle cx="987.5" cy="347.8" r="1.6" fill="#ffffff"/>
          <ellipse class="eyelid" cx="986" cy="350" rx="11.5" ry="10.5" fill="#fbf0d8"/>
        </g>
        <path d="M976 339 C984 333 994 333 1002 339" fill="none" stroke="#6b4a32" stroke-width="3.5" stroke-linecap="round"/>

        <!-- pouch -->
        <g id="pouchGroup">
          <path d="M992 379 C1000 414 1026 466 1082 486 C1128 501 1170 468 1192 432 C1148 421 1092 406 1036 396 C1015 392 1000 386 992 379 Z" fill="url(#pouchGrad)" stroke="#8e481a" stroke-width="4" stroke-linejoin="round"/>
          <path d="M1022 420 C1048 458 1086 474 1120 467" fill="none" stroke="#ffe7b0" stroke-width="5" stroke-linecap="round" opacity=".65"/>
          <animateTransform attributeName="transform" type="rotate" values="-1.1 996 386;1.1 996 386;-1.1 996 386" dur="3.4s" repeatCount="indefinite"/>
        </g>

        <!-- upper beak -->
        <path d="M994 354 C1050 356 1114 374 1189 410 C1198 414 1202 422 1196 430 C1172 429 1108 413 1044 402 C1014 397 994 386 988 372 Z" fill="url(#beakGrad)" stroke="#8e481a" stroke-width="4" stroke-linejoin="round"/>
        <path d="M1010 360 C1060 364 1110 380 1160 402" fill="none" stroke="#ffe9a8" stroke-width="4" stroke-linecap="round" opacity=".55"/>
        <path d="M994 387 C1050 398 1112 414 1192 430" fill="none" stroke="#7c3d17" stroke-width="3.5" stroke-linecap="round"/>
        <ellipse cx="1028" cy="368" rx="7" ry="3.5" transform="rotate(12 1028 368)" fill="#8e481a" opacity=".45"/>

        <!-- scarf tails -->
        <path id="scarfFar" d="M897 446 C860 436 822 448 784 438 C762 432 744 438 728 448 C744 456 762 458 784 456 C822 462 860 454 897 458 Z" fill="#c74333" stroke="#8a2c22" stroke-width="3" stroke-linejoin="round"/>
        <path id="scarfMain" d="M902 438 C860 420 816 446 774 428 C746 416 722 426 700 440 C722 452 748 452 774 448 C816 464 860 442 902 454 Z" fill="url(#scarfGrad)" stroke="#8a2c22" stroke-width="3" stroke-linejoin="round"/>

        <!-- scarf collar -->
        <path d="M882 452 C902 430 930 424 950 438" fill="none" stroke="#8a2c22" stroke-width="27" stroke-linecap="round"/>
        <path d="M882 452 C902 430 930 424 950 438" fill="none" stroke="url(#scarfGrad)" stroke-width="20" stroke-linecap="round"/>
        <circle cx="899" cy="440" r="12" fill="#d94432" stroke="#8a2c22" stroke-width="3"/>
        <circle cx="895" cy="436" r="3.5" fill="#ff9a78" opacity=".7"/>

        <!-- near wing -->
        <g>
          <animateTransform attributeName="transform" type="rotate" values="-1.2 850 480;1.4 850 480;-1.2 850 480" dur="2.4s" repeatCount="indefinite"/>
          <path d="M842 468 C870 456 904 470 936 500 C964 526 990 548 1014 554 C1020 558 1018 566 1008 568 C982 566 956 560 930 548 C894 532 862 516 840 500 C832 488 832 476 842 468 Z" fill="url(#featherGrad)" stroke="#6b4a32" stroke-width="4" stroke-linejoin="round"/>
          <path d="M884 492 C878 508 880 522 890 532 M910 510 C906 526 910 542 922 550 M938 530 C936 544 944 556 956 562" fill="none" stroke="#c39b69" stroke-width="2.6" stroke-linecap="round" opacity=".7"/>
        </g>
      </g>

      <!-- handlebar and bell -->
      <g fill="none" stroke-linecap="round" stroke-linejoin="round">
        <path d="M972 592 C978 572 990 558 1008 554 C1020 551 1030 553 1038 560" stroke="#7c2b22" stroke-width="12"/>
        <path d="M972 592 C978 572 990 558 1008 554 C1020 551 1030 553 1038 560" stroke="#f4d8ad" stroke-width="7"/>
        <path d="M1022 553 L1040 560" stroke="#17363c" stroke-width="13"/>
      </g>
      <circle cx="1014" cy="545" r="10" fill="#f6b646" stroke="#7c4b1c" stroke-width="3"/>
      <circle cx="1011" cy="542" r="3" fill="#fff0bf" opacity=".8"/>

      <!-- fish in basket -->
      <g transform="translate(1074 518) rotate(-18)">
        <g>
          <animateTransform attributeName="transform" type="rotate" values="-4;4;-4" dur="2.4s" repeatCount="indefinite"/>
          <path d="M-12 -10 L-36 -24 L-28 -4 L-42 8 L-14 10 Z" fill="#7fbccb" stroke="#28546a" stroke-width="3.5" stroke-linejoin="round"/>
          <path d="M-18 -8 C-12 -26 12 -28 22 -10 C28 2 20 16 8 20 C-4 24 -20 12 -18 -8 Z" fill="url(#fishGrad)" stroke="#28546a" stroke-width="3.5" stroke-linejoin="round"/>
          <circle cx="10" cy="-5" r="3.6" fill="#18323f"/>
          <circle cx="8.8" cy="-6.2" r="1.2" fill="#ffffff"/>
          <path d="M-4 -8 C2 -14 8 -14 13 -10" fill="none" stroke="#e1f5f2" stroke-width="2.2" stroke-linecap="round" opacity=".75"/>
        </g>
      </g>

      <!-- basket -->
      <path d="M1016 540 L1102 535 L1092 614 L1028 621 Z" fill="url(#basketGrad)" stroke="#6f4520" stroke-width="5" stroke-linejoin="round"/>
      <g clip-path="url(#basketClip)" fill="none" stroke="#f0c27d" stroke-width="2.4" opacity=".55">
        <path d="M1008 558 H1110 M1008 578 H1110 M1008 598 H1110"/>
        <path d="M1034 540 L1042 624 M1058 540 L1062 624 M1082 540 L1084 624"/>
        <path d="M1020 540 L1048 622 M1050 540 L1078 622 M1080 540 L1096 622" stroke-width="1.6" opacity=".7"/>
      </g>
      <path d="M1012 540 L1105 534" fill="none" stroke="#6f4520" stroke-width="12" stroke-linecap="round"/>
      <path d="M1012 540 L1105 534" fill="none" stroke="#f0c27d" stroke-width="6" stroke-linecap="round"/>
      <path d="M1008 555 L1020 540" fill="none" stroke="#6f4520" stroke-width="5" stroke-linecap="round"/>
    </g>
  </svg>

<main class="story">
  <div class="story-inner">
    <header class="intro">
      <h1>鹈鹕骑自行车</h1>
      <p class="lede">黄昏时分，一只围着珊瑚色围巾的鹈鹕沿着海边公路慢慢骑行，车篮里还装着刚买回来的鱼。世界向后退，它只顾往前。</p>
    </header>

    <dl class="meta" aria-label="作品信息">
      <div>
        <dt>创建日期</dt>
        <dd>2026-12-15</dd>
      </div>
      <div>
        <dt>使用模型</dt>
        <dd>deepseek-v4.1-flash</dd>
      </div>
      <div>
        <dt>使用 Skill</dt>
        <dd>frontend-design</dd>
      </div>
      <div>
        <dt>Agent 平台</dt>
        <dd>ZCode</dd>
      </div>
    </dl>

    <div class="notes">
      <section>
        <h2>画面</h2>
        <p>傍晚的海边公路被夕阳照成蜜桃色。鹈鹕围着珊瑚色围巾，骑一辆朱红色自行车，车篮里装着一条银蓝色的鱼。远处的灯塔、帆船和一层层海浪把画面推到海岸线上，近处的路面则随着车轮向后退去。</p>
      </section>
      <section>
        <h2>动作</h2>
        <p>自行车原地向前，世界向左流动：车轮按轮径与路面速度同步旋转，曲柄带动双腿做逆向运动学屈伸，身体随踏频轻轻起伏；围巾、喉囊、翅膀、云、海浪和灯塔光束各自以不同节奏摆动。所有动作都在同一个 SVG 里循环。</p>
      </section>
      <section>
        <h2>文件</h2>
        <p>这是一个单独的 HTML 文件：SVG、CSS 和 JavaScript 全部内联，没有外部样式、脚本、字体、图片或网络请求。画面按 16:9 的舞台绘制，用 xMidYMid slice 铺满视口；窄屏会把骑手缩放居中，系统开启“减少动态效果”时画面定格。</p>
      </section>
    </div>

    <footer class="colophon">
      <span>单文件 SVG 动画</span>
      <span>2026 年 12 月 15 日</span>
    </footer>
  </div>
</main>

<script>
(() => {
  const scene = document.getElementById(''scene'');
  const reduceMotion = window.matchMedia(''(prefers-reduced-motion: reduce)'').matches;

  const rearSpin = document.getElementById(''rearSpin'');
  const frontSpin = document.getElementById(''frontSpin'');
  const roadDashes = document.getElementById(''roadDashes'');
  const chainringSpin = document.getElementById(''chainringSpin'');
  const chainPath = document.getElementById(''chainPath'');

  const crankNearOutline = document.getElementById(''crankNearOutline'');
  const crankNearInner = document.getElementById(''crankNearInner'');
  const crankFarLine = document.getElementById(''crankFarLine'');
  const pedalNearG = document.getElementById(''pedalNearG'');
  const pedalFarG = document.getElementById(''pedalFarG'');
  const footNearG = document.getElementById(''footNearG'');
  const footFarG = document.getElementById(''footFarG'');

  const legNearOutline = document.getElementById(''legNearOutline'');
  const legNearInner = document.getElementById(''legNearInner'');
  const legFarOutline = document.getElementById(''legFarOutline'');
  const legFarInner = document.getElementById(''legFarInner'');

  const rider = document.getElementById(''rider'');
  const scarfMain = document.getElementById(''scarfMain'');
  const scarfFar = document.getElementById(''scarfFar'');

  const cyclist = document.getElementById(''cyclist'');
  const sunSystem = document.getElementById(''sunSystem'');
  const cloudPortrait = document.getElementById(''cloudPortrait'');

  const BB = { x: 835, y: 704 };
  const CRANK_RADIUS = 40;
  const WHEEL_RADIUS = 86;
  const ROAD_SPEED = 360;
  const ROAD_TILE = 120;
  const CRANK_PERIOD = 1.9;
  const THIGH = 88;
  const SHIN = 88;
  const NEAR_HIP = { x: 804, y: 582 };
  const FAR_HIP = { x: 794, y: 580 };
  const SCARF_BASE = { x: 902, y: 438 };
  const SCARF_BASE_FAR = { x: 897, y: 446 };

  const fmt = (n) => (Math.round(n * 10) / 10).toString();

  function solveKnee(hip, foot) {
    let dx = foot.x - hip.x;
    let dy = foot.y - hip.y;
    let d = Math.hypot(dx, dy);
    const maxD = THIGH + SHIN - 0.8;
    const minD = Math.abs(THIGH - SHIN) + 0.8;

    if (d > maxD) {
      const k = maxD / d;
      dx *= k;
      dy *= k;
      d = maxD;
    } else if (d < minD) {
      const k = minD / d;
      dx *= k;
      dy *= k;
      d = minD;
    }

    const a = (THIGH * THIGH - SHIN * SHIN + d * d) / (2 * d);
    const h = Math.sqrt(Math.max(0, THIGH * THIGH - a * a));
    const mx = hip.x + (dx * a) / d;
    const my = hip.y + (dy * a) / d;

    // Bend the knee toward the front of the bicycle.
    return {
      x: mx + (dy / d) * h,
      y: my - (dx / d) * h
    };
  }

  function legPath(hip, knee, ankle) {
    return ''M '' + fmt(hip.x) + '' '' + fmt(hip.y) +
      '' L '' + fmt(knee.x) + '' '' + fmt(knee.y) +
      '' L '' + fmt(ankle.x) + '' '' + fmt(ankle.y);
  }

  function ribbonPath(baseX, baseY, length, amp, phase, thickness, t, lift) {
    const segments = 22;
    const top = [];
    const bottom = [];

    for (let i = 0; i <= segments; i++) {
      const u = i / segments;
      const x = baseX - length * u;
      const envelope = Math.pow(u, 0.72);
      const wave = Math.sin(u * 5.4 - t * 3.2 + phase) * amp * envelope;
      const flutter = Math.sin(u * 2.2 + t * 1.4 + phase) * amp * 0.22 * envelope;
      const y = baseY + lift * u + wave + flutter;
      const half = (thickness * (1 - 0.46 * u)) / 2;
      top.push([x, y - half]);
      bottom.push([x, y + half]);
    }

    let d = ''M '' + fmt(top[0][0]) + '' '' + fmt(top[0][1]);
    for (let i = 1; i < top.length; i++) {
      d += '' L '' + fmt(top[i][0]) + '' '' + fmt(top[i][1]);
    }
    for (let i = bottom.length - 1; i >= 0; i--) {
      d += '' L '' + fmt(bottom[i][0]) + '' '' + fmt(bottom[i][1]);
    }
    return d + '' Z'';
  }

  function updateLayout() {
    const vw = window.innerWidth || 1;
    const vh = window.innerHeight || 1;
    const aspect = vw / vh;

    if (aspect < 1.25) {
      const visibleWidth = 900 * aspect;
      const scale = Math.min(1, Math.max(0.5, (visibleWidth * 0.86) / 590));
      cyclist.setAttribute(
        ''transform'',
        ''translate(800 784) scale('' + scale.toFixed(4) + '') translate(-905 -784)''
      );
    } else {
      cyclist.removeAttribute(''transform'');
    }

    if (aspect < 0.95) {
      sunSystem.setAttribute(''transform'', ''translate(-428 12)'');
      cloudPortrait.setAttribute(''transform'', ''translate(690 128) scale(.9)'');
    } else {
      sunSystem.removeAttribute(''transform'');
      cloudPortrait.setAttribute(''transform'', ''translate(520 84) scale(.76)'');
    }
  }

  function render(ms) {
    const t = reduceMotion ? 0 : ms / 1000;

    // Road and wheels share the same ground speed.
    const roadOffset = (t * ROAD_SPEED) % ROAD_TILE;
    roadDashes.setAttribute(''transform'', ''translate('' + fmt(-roadOffset) + '' 0)'');

    const wheelDeg = ((t * ROAD_SPEED) / WHEEL_RADIUS) * (180 / Math.PI);
    rearSpin.setAttribute(''transform'', ''rotate('' + fmt(wheelDeg) + '')'');
    frontSpin.setAttribute(''transform'', ''rotate('' + fmt(wheelDeg) + '')'');

    // Crank, pedals and legs.
    const crankAngle = t * ((Math.PI * 2) / CRANK_PERIOD);
    const cos = Math.cos(crankAngle);
    const sin = Math.sin(crankAngle);

    const pedalNear = {
      x: BB.x + CRANK_RADIUS * cos,
      y: BB.y + CRANK_RADIUS * sin
    };
    const pedalFar = {
      x: BB.x - CRANK_RADIUS * cos,
      y: BB.y - CRANK_RADIUS * sin
    };

    chainringSpin.setAttribute(''transform'', ''rotate('' + fmt(crankAngle * (180 / Math.PI)) + '')'');
    chainPath.setAttribute(''stroke-dashoffset'', fmt(-((t * 80) % 11)));

    crankNearOutline.setAttribute(''x2'', fmt(pedalNear.x));
    crankNearOutline.setAttribute(''y2'', fmt(pedalNear.y));
    crankNearInner.setAttribute(''x2'', fmt(pedalNear.x));
    crankNearInner.setAttribute(''y2'', fmt(pedalNear.y));
    crankFarLine.setAttribute(''x2'', fmt(pedalFar.x));
    crankFarLine.setAttribute(''y2'', fmt(pedalFar.y));

    pedalNearG.setAttribute(''transform'', ''translate('' + fmt(pedalNear.x) + '' '' + fmt(pedalNear.y) + '')'');
    pedalFarG.setAttribute(''transform'', ''translate('' + fmt(pedalFar.x) + '' '' + fmt(pedalFar.y) + '')'');
    footNearG.setAttribute(''transform'', ''translate('' + fmt(pedalNear.x) + '' '' + fmt(pedalNear.y) + '')'');
    footFarG.setAttribute(''transform'', ''translate('' + fmt(pedalFar.x) + '' '' + fmt(pedalFar.y) + '')'');

    const bob = 2.3 * Math.sin(crankAngle * 2 + 0.5);
    rider.setAttribute(''transform'', ''translate(0 '' + fmt(bob) + '')'');

    const nearHip = { x: NEAR_HIP.x, y: NEAR_HIP.y + bob };
    const farHip = { x: FAR_HIP.x, y: FAR_HIP.y + bob };
    const nearAnkle = { x: pedalNear.x - 2, y: pedalNear.y - 6 };
    const farAnkle = { x: pedalFar.x - 2, y: pedalFar.y - 6 };

    const nearKnee = solveKnee(nearHip, nearAnkle);
    const farKnee = solveKnee(farHip, farAnkle);

    const nearD = legPath(nearHip, nearKnee, nearAnkle);
    const farD = legPath(farHip, farKnee, farAnkle);

    legNearOutline.setAttribute(''d'', nearD);
    legNearInner.setAttribute(''d'', nearD);
    legFarOutline.setAttribute(''d'', farD);
    legFarInner.setAttribute(''d'', farD);

    // Scarf ribbons.
    scarfMain.setAttribute(
      ''d'',
      ribbonPath(SCARF_BASE.x, SCARF_BASE.y, 176, 16, 0, 17, t, -14)
    );
    scarfFar.setAttribute(
      ''d'',
      ribbonPath(SCARF_BASE_FAR.x, SCARF_BASE_FAR.y, 128, 12, 1.8, 11, t, -8)
    );
  }

  updateLayout();

  if (reduceMotion) {
    if (scene.pauseAnimations) {
      scene.pauseAnimations();
      scene.setCurrentTime(0);
    }
    render(0);
  } else {
    const tick = (now) => {
      render(now);
      window.requestAnimationFrame(tick);
    };
    window.requestAnimationFrame(tick);
  }

  window.addEventListener(''resize'', () => {
    updateLayout();
    if (reduceMotion) render(0);
  });
})();
</script>
</body>
</html>
', '2026-12-15 00:00:00', '2026-12-15 00:00:00');
INSERT INTO evolution_works(title, work_date, platform, model, description, event_title, event_date, artifact_filename, artifact_html, created_at, updated_at) VALUES ('鹈鹕骑自行车', '2026-12-16', 'OpenCode', 'deepseek-v4.1-flash-free', '首屏为铺满视口的鹈鹕骑自行车 SVG 动画，下方为制作信息说明区；单文件、零外部依赖。', 'DeepSeek 发布 V4.1-Flash-1214', '2026-12-14', 'pelican-riding-bicycle-2026-12-16-deepseek-v4.1-flash-free.html', '<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>鹈鹕骑自行车</title>
<style>
  :root {
    --ink: #1b1538;
    --plum: #140f2c;
    --cream: #fff3df;
    --gold: #ffd166;
    --coral: #ff5c72;
    --teal: #25d6c2;
  }
  * { box-sizing: border-box; }
  html { background: #140f2c; scroll-behavior: smooth; }
  body {
    margin: 0;
    padding: 0;
    background: #140f2c;
    color: var(--cream);
    font-family: system-ui, -apple-system, "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", sans-serif;
    -webkit-font-smoothing: antialiased;
    overflow-x: hidden;
  }
  .hero {
    display: block;
    width: 100vw;
    height: 100vh;
    background: #140f2c;
  }
  ::selection { background: #ff5c72; color: #fff8eb; }

  /* ---------- Scene motion ---------- */
  .cloud-a { animation: driftA 30s ease-in-out infinite alternate; }
  .cloud-b { animation: driftB 24s ease-in-out infinite alternate; }
  .cloud-c { animation: driftA 36s ease-in-out -8s infinite alternate-reverse; }
  .cloud-d { animation: driftB 28s ease-in-out -5s infinite alternate; }
  .cloud-e { animation: driftC 22s ease-in-out infinite alternate; }
  .cloud-f { animation: driftC 17s ease-in-out -6s infinite alternate-reverse; }
  .twinkle { animation: twinkle var(--dur, 3.4s) ease-in-out var(--delay, 0s) infinite alternate; }
  .glint { transform-box: fill-box; transform-origin: center; animation: glint var(--dur, 2.6s) ease-in-out var(--delay, 0s) infinite alternate; }
  .leaping-fish {
    opacity: 0;
    animation: fishJump 6.8s cubic-bezier(.37, .02, .55, .98) infinite;
  }
  .splash { transform-box: fill-box; transform-origin: center; opacity: 0; animation: splash 6.8s ease-out infinite; }
  .whoosh { transform-box: fill-box; transform-origin: right center; animation: whoosh 1.9s cubic-bezier(.25, .5, .4, 1) infinite; opacity: 0; }
  .reed-l { transform-box: fill-box; transform-origin: 50% 100%; animation: swayL 4.6s ease-in-out infinite alternate; }
  .reed-r { transform-box: fill-box; transform-origin: 50% 100%; animation: swayR 5.4s ease-in-out -.8s infinite alternate; }
  .ember { animation: emberFloat var(--dur, 6s) ease-in-out var(--delay, 0s) infinite alternate; }

  @keyframes driftA { from { transform: translateX(-24px); } to { transform: translateX(26px); } }
  @keyframes driftB { from { transform: translateX(20px); } to { transform: translateX(-26px); } }
  @keyframes driftC { from { transform: translateX(-14px); } to { transform: translateX(18px); } }
  @keyframes twinkle { from { opacity: .18; } to { opacity: .95; } }
  @keyframes glint {
    from { transform: scaleX(.72); opacity: .28; }
    to   { transform: scaleX(1.08); opacity: .9; }
  }
  @keyframes fishJump {
    0%, 9%   { opacity: 0; transform: translate(-14px, 34px) rotate(-46deg) scale(.86); }
    14%      { opacity: 1; }
    30%      { opacity: 1; transform: translate(12px, -8px) rotate(-32deg) scale(.96); }
    50%      { opacity: 1; transform: translate(38px, -32px) rotate(-8deg) scale(1); }
    68%      { opacity: 1; transform: translate(68px, -8px) rotate(28deg) scale(.96); }
    84%      { opacity: 1; transform: translate(94px, 34px) rotate(52deg) scale(.86); }
    86%, 100%{ opacity: 0; transform: translate(98px, 40px) rotate(58deg) scale(.8); }
  }
  @keyframes splash {
    0%, 80%   { opacity: 0; transform: scale(.4); }
    84%       { opacity: .85; transform: scale(.8); }
    96%, 100% { opacity: 0; transform: scale(1.55); }
  }
  @keyframes whoosh {
    0%   { opacity: 0; transform: translateX(26px) scaleX(.45); }
    30%  { opacity: .65; }
    100% { opacity: 0; transform: translateX(-64px) scaleX(1.15); }
  }
  @keyframes swayL { from { transform: rotate(-1.4deg); } to { transform: rotate(1.8deg); } }
  @keyframes swayR { from { transform: rotate(1.6deg); } to { transform: rotate(-1.5deg); } }
  @keyframes emberFloat {
    0%   { opacity: .15; transform: translate(0, 8px); }
    50%  { opacity: .9; }
    100% { opacity: .2; transform: translate(var(--dx, 14px), -22px); }
  }

  /* ---------- Story / colophon ---------- */
  .story {
    position: relative;
    padding: clamp(76px, 9vw, 136px) 24px clamp(64px, 8vw, 112px);
    background:
      radial-gradient(900px 480px at 88% 0%, rgba(255, 118, 94, .2), transparent 66%),
      radial-gradient(760px 520px at 0% 100%, rgba(37, 214, 194, .11), transparent 68%),
      #140f2c;
    overflow: hidden;
  }
  .story::before {
    content: "";
    position: absolute;
    inset: 0 0 auto 0;
    height: 6px;
    background: linear-gradient(90deg, #ffd166, #ff7a5f 28%, #ff4f7b 54%, #7a3a92 78%, #25d6c2);
  }
  .story__inner { position: relative; max-width: 1120px; margin: 0 auto; }
  .masthead { display: grid; gap: 20px; margin-bottom: clamp(44px, 5.2vw, 76px); }
  .masthead__kicker {
    margin: 0;
    display: flex;
    align-items: center;
    gap: 13px;
    color: var(--gold);
    font-size: .875rem;
    font-weight: 600;
    letter-spacing: .22em;
  }
  .masthead__kicker::before { content: ""; width: 36px; height: 2px; border-radius: 2px; background: var(--coral); }
  .masthead h1 {
    margin: 0;
    font-family: "Songti SC", "STSong", "Noto Serif CJK SC", "Source Han Serif SC", "SimSun", Georgia, serif;
    font-weight: 900;
    font-size: clamp(3.4rem, 8.4vw, 7.5rem);
    line-height: 1;
    letter-spacing: .02em;
    color: #fff5e2;
    text-wrap: balance;
  }
  .masthead__sub {
    margin: 0;
    font-family: Georgia, "Times New Roman", serif;
    font-style: italic;
    font-size: clamp(1.05rem, 1.8vw, 1.42rem);
    color: #ffb495;
    letter-spacing: .012em;
  }
  .spread {
    display: grid;
    grid-template-columns: minmax(0, 1.35fr) minmax(300px, .8fr);
    gap: clamp(40px, 6vw, 86px);
    align-items: start;
  }
  .essay p {
    margin: 0 0 1.25em;
    max-width: 36em;
    font-size: clamp(1rem, 1.25vw, 1.12rem);
    line-height: 1.95;
    color: #e6daec;
  }
  .essay__lead {
    font-size: clamp(1.18rem, 1.7vw, 1.4rem) !important;
    line-height: 1.85 !important;
    color: #fff3df !important;
  }
  .essay__lead::first-letter {
    float: left;
    padding: .07em .15em 0 0;
    font-family: "Songti SC", "STSong", Georgia, serif;
    font-weight: 900;
    font-size: 3.45em;
    line-height: .86;
    color: var(--gold);
  }
  .essay h2, .dossier h2 {
    display: flex;
    align-items: center;
    gap: 12px;
    margin: 2.3em 0 1.1em;
    font-family: "Songti SC", "STSong", "Noto Serif CJK SC", Georgia, serif;
    font-size: 1.32rem;
    font-weight: 700;
    letter-spacing: .06em;
    color: #fff3df;
  }
  .essay h2::after { content: ""; flex: 1; height: 1px; background: linear-gradient(90deg, rgba(255, 209, 102, .55), transparent); }
  .motion-list { list-style: none; margin: 0; padding: 0; border-top: 1px solid rgba(255, 243, 223, .15); }
  .motion-list li {
    display: grid;
    grid-template-columns: 7.4em minmax(0, 1fr);
    gap: 1.15em;
    padding: 16px 0;
    border-bottom: 1px solid rgba(255, 243, 223, .15);
    font-size: .97rem;
    line-height: 1.8;
    color: #d8cce0;
  }
  .motion-list strong { color: var(--gold); font-weight: 600; letter-spacing: .04em; }
  .dossier {
    position: relative;
    margin-top: 44px;
    padding: 34px 32px 28px;
    border: 1px solid rgba(255, 209, 102, .28);
    border-radius: 28px 28px 28px 8px;
    background: linear-gradient(160deg, rgba(255, 243, 223, .075), rgba(255, 243, 223, .025));
  }
  .dossier::before {
    content: "";
    position: absolute;
    top: -21px;
    right: 30px;
    width: 42px;
    height: 42px;
    border-radius: 50%;
    background: radial-gradient(circle at 35% 30%, #fff3c4, #ffd166 45%, #ff6b57 100%);
    box-shadow: 0 0 0 7px rgba(255, 107, 94, .16), 0 0 30px rgba(255, 140, 94, .45);
  }
  .dossier h2 { margin: 0 0 10px; }
  .dossier dl { margin: 0; }
  .dossier dl > div {
    display: grid;
    grid-template-columns: 6.6em minmax(0, 1fr);
    gap: 14px;
    align-items: baseline;
    padding: 15px 0;
    border-bottom: 1px dashed rgba(255, 243, 223, .22);
  }
  .dossier dt { color: #ffb495; font-size: .875rem; letter-spacing: .08em; }
  .dossier dd { margin: 0; color: #fff6e8; font-size: 1rem; font-weight: 600; line-height: 1.55; overflow-wrap: anywhere; }
  .dossier__foot { margin: 20px 0 0; color: #a99bbd; font-size: .84rem; line-height: 1.8; }

  @media (max-width: 860px) {
    .spread { grid-template-columns: minmax(0, 1fr); gap: 20px; }
    .dossier { margin-top: 26px; max-width: 520px; }
    .motion-list li { grid-template-columns: 6.6em minmax(0, 1fr); gap: .8em; }
  }
  @media (max-width: 520px) {
    .story { padding-left: 20px; padding-right: 20px; }
    .dossier { padding: 30px 22px 24px; }
    .dossier dl > div { grid-template-columns: 6.2em minmax(0, 1fr); gap: 10px; }
    .motion-list li { grid-template-columns: 1fr; gap: 4px; }
  }
  @media (prefers-reduced-motion: reduce) {
    html { scroll-behavior: auto; }
    .hero * { animation: none !important; }
  }
</style>
</head>
<body>

<svg id="scene" class="hero" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1600 1000" width="100vw" height="100vh" preserveAspectRatio="xMidYMid slice" role="img" aria-labelledby="sceneTitle sceneDesc">
  <title id="sceneTitle">鹈鹕骑自行车</title>
  <desc id="sceneDesc">落日把海面染成金红与深紫，一只围着珊瑚色围巾、戴着青色小帽的鹈鹕，正蹬着一辆青绿色复古自行车沿海滨木栈道前行，车篮里还探出一条鱼。</desc>

  <defs>
    <linearGradient id="skyGrad" x1="0" y1="0" x2="0" y2="640" gradientUnits="userSpaceOnUse">
      <stop offset="0" stop-color="#0d1033"/>
      <stop offset=".26" stop-color="#281b5d"/>
      <stop offset=".5" stop-color="#6a2976"/>
      <stop offset=".7" stop-color="#c13e6e"/>
      <stop offset=".86" stop-color="#ff775e"/>
      <stop offset="1" stop-color="#ffc46b"/>
    </linearGradient>
    <radialGradient id="sunHalo" cx=".5" cy=".5" r=".5">
      <stop offset="0" stop-color="#ffe09a" stop-opacity=".62"/>
      <stop offset=".38" stop-color="#ff9f6b" stop-opacity=".34"/>
      <stop offset=".72" stop-color="#ff6f70" stop-opacity=".12"/>
      <stop offset="1" stop-color="#ff6f70" stop-opacity="0"/>
    </radialGradient>
    <radialGradient id="sunGrad" cx=".36" cy=".32" r=".8">
      <stop offset="0" stop-color="#fff9d8"/>
      <stop offset=".4" stop-color="#ffdc7c"/>
      <stop offset=".78" stop-color="#ff9c58"/>
      <stop offset="1" stop-color="#ff6757"/>
    </radialGradient>
    <linearGradient id="seaGrad" x1="0" y1="620" x2="0" y2="812" gradientUnits="userSpaceOnUse">
      <stop offset="0" stop-color="#ffb571"/>
      <stop offset=".09" stop-color="#e66b70"/>
      <stop offset=".27" stop-color="#923b80"/>
      <stop offset=".53" stop-color="#3b2d7b"/>
      <stop offset=".8" stop-color="#143b6d"/>
      <stop offset="1" stop-color="#0b2e59"/>
    </linearGradient>
    <linearGradient id="horizonGlow" x1="0" y1="0" x2="1600" y2="0" gradientUnits="userSpaceOnUse">
      <stop offset="0" stop-color="#ffcf8a" stop-opacity=".15"/>
      <stop offset=".45" stop-color="#ffe1a8" stop-opacity=".6"/>
      <stop offset=".72" stop-color="#fff0c2" stop-opacity=".95"/>
      <stop offset="1" stop-color="#ffcf8a" stop-opacity=".3"/>
    </linearGradient>
    <linearGradient id="boardGrad" x1="0" y1="800" x2="0" y2="1010" gradientUnits="userSpaceOnUse">
      <stop offset="0" stop-color="#74305e"/>
      <stop offset=".18" stop-color="#492456"/>
      <stop offset=".48" stop-color="#281a44"/>
      <stop offset=".8" stop-color="#18112f"/>
      <stop offset="1" stop-color="#120d27"/>
    </linearGradient>
    <linearGradient id="frameGrad" x1="600" y1="500" x2="990" y2="720" gradientUnits="userSpaceOnUse">
      <stop offset="0" stop-color="#8efbea"/>
      <stop offset=".42" stop-color="#27d9c5"/>
      <stop offset="1" stop-color="#0b8fa5"/>
    </linearGradient>
    <linearGradient id="bodyGrad" x1="700" y1="330" x2="790" y2="560" gradientUnits="userSpaceOnUse">
      <stop offset="0" stop-color="#fffef9"/>
      <stop offset=".52" stop-color="#ffeed6"/>
      <stop offset="1" stop-color="#f3c3a2"/>
    </linearGradient>
    <linearGradient id="wingGrad" x1="780" y1="380" x2="940" y2="510" gradientUnits="userSpaceOnUse">
      <stop offset="0" stop-color="#fffaf0"/>
      <stop offset=".6" stop-color="#ffe8cf"/>
      <stop offset="1" stop-color="#f2c0a0"/>
    </linearGradient>
    <linearGradient id="pouchGrad" x1="1000" y1="304" x2="1015" y2="446" gradientUnits="userSpaceOnUse">
      <stop offset="0" stop-color="#ffd36c"/>
      <stop offset=".5" stop-color="#ff9955"/>
      <stop offset="1" stop-color="#ee5f57"/>
    </linearGradient>
    <linearGradient id="billGrad" x1="950" y1="285" x2="1165" y2="350" gradientUnits="userSpaceOnUse">
      <stop offset="0" stop-color="#ffd978"/>
      <stop offset=".55" stop-color="#ffb24f"/>
      <stop offset="1" stop-color="#ff8b42"/>
    </linearGradient>
    <linearGradient id="scarfGrad" x1="1" y1="0" x2="0" y2="0">
      <stop offset="0" stop-color="#ff7d8d"/>
      <stop offset=".55" stop-color="#ff4f70"/>
      <stop offset="1" stop-color="#ea355f"/>
    </linearGradient>
    <linearGradient id="capGrad" x1="880" y1="230" x2="955" y2="285" gradientUnits="userSpaceOnUse">
      <stop offset="0" stop-color="#4be8d6"/>
      <stop offset=".6" stop-color="#1cc5b6"/>
      <stop offset="1" stop-color="#0e97a9"/>
    </linearGradient>
    <linearGradient id="leatherGrad" x1="670" y1="492" x2="790" y2="520" gradientUnits="userSpaceOnUse">
      <stop offset="0" stop-color="#e09a5b"/>
      <stop offset="1" stop-color="#9c5438"/>
    </linearGradient>
    <linearGradient id="basketGrad" x1="1020" y1="480" x2="1035" y2="546" gradientUnits="userSpaceOnUse">
      <stop offset="0" stop-color="#e8a866"/>
      <stop offset=".6" stop-color="#c37f4c"/>
      <stop offset="1" stop-color="#995a3a"/>
    </linearGradient>
    <linearGradient id="fishGrad" x1="1040" y1="438" x2="1074" y2="484" gradientUnits="userSpaceOnUse">
      <stop offset="0" stop-color="#c9fbf4"/>
      <stop offset=".5" stop-color="#67d9dc"/>
      <stop offset="1" stop-color="#2a9db9"/>
    </linearGradient>
    <radialGradient id="vignetteGrad" cx=".5" cy=".5" r=".72">
      <stop offset=".56" stop-color="#08051a" stop-opacity="0"/>
      <stop offset="1" stop-color="#08051a" stop-opacity=".56"/>
    </radialGradient>
    <linearGradient id="beamGrad" x1="168" y1="450" x2="660" y2="450" gradientUnits="userSpaceOnUse">
      <stop offset="0" stop-color="#fff0bc" stop-opacity=".8"/>
      <stop offset=".45" stop-color="#ffd98d" stop-opacity=".28"/>
      <stop offset="1" stop-color="#ffd98d" stop-opacity="0"/>
    </linearGradient>
    <filter id="softBlur" x="-50%" y="-50%" width="200%" height="200%">
      <feGaussianBlur stdDeviation="7"/>
    </filter>

    <clipPath id="basketClip">
      <path d="M 980 480 L 1086 480 L 1064 534 C 1062 541 1057 545 1049 545 L 1016 545 C 1008 545 1004 541 1001 534 Z"/>
    </clipPath>

    <pattern id="waveFarPattern" width="260" height="22" patternUnits="userSpaceOnUse">
      <path d="M0 11 q 32.5 -7 65 0 t 65 0 t 65 0 t 65 0" fill="none" stroke="#ffe2b6" stroke-width="2" opacity=".6"/>
      <path d="M 24 4 h 26 M 152 18 h 34 M 208 4 h 18" fill="none" stroke="#fff3d8" stroke-width="2" stroke-linecap="round" opacity=".32"/>
    </pattern>
    <pattern id="waveMidPattern" width="420" height="34" patternUnits="userSpaceOnUse">
      <path d="M0 17 q 52.5 -11 105 0 t 105 0 t 105 0 t 105 0" fill="none" stroke="#8be9e2" stroke-width="2.6" opacity=".36"/>
      <path d="M0 28 q 70 -8 140 0 t 140 0 t 140 0" fill="none" stroke="#ffa6b2" stroke-width="2.2" opacity=".26"/>
      <path d="M 64 9 h 54 M 286 25 h 46" fill="none" stroke="#ffe4c8" stroke-width="2.4" stroke-linecap="round" opacity=".36"/>
    </pattern>
    <pattern id="waveNearPattern" width="560" height="42" patternUnits="userSpaceOnUse">
      <path d="M0 18 q 70 -22 140 0 t 140 0 t 140 0 t 140 0" fill="none" stroke="#4fd1d8" stroke-width="4" opacity=".4"/>
      <path d="M0 12 q 70 -18 140 0 t 140 0 t 140 0 t 140 0" fill="none" stroke="#b2f8f0" stroke-width="1.8" opacity=".34"/>
      <path d="M 104 5 h 48 M 384 27 h 62" fill="none" stroke="#ffecd4" stroke-width="3" stroke-linecap="round" opacity=".38"/>
    </pattern>
    <pattern id="plankPattern" width="420" height="200" patternUnits="userSpaceOnUse">
      <g fill="none" stroke-linecap="round">
        <g stroke="#ffcf9f" opacity=".2" stroke-width="2">
          <path d="M0 18 H420 M0 38 H420 M0 64 H420 M0 98 H420 M0 140 H420 M0 190 H420"/>
        </g>
        <g stroke="#0d0822" opacity=".36" stroke-width="2.2">
          <path d="M0 21 H420 M0 41 H420 M0 68 H420 M0 103 H420 M0 146 H420 M0 197 H420"/>
          <path d="M80 0 V18 M260 0 V18 M370 0 V18 M30 21 V38 M170 21 V38 M310 21 V38 M400 21 V38 M110 41 V64 M250 41 V64 M380 41 V64 M50 68 V98 M190 68 V98 M330 68 V98 M120 103 V140 M300 103 V140 M40 146 V190 M240 146 V190 M390 146 V190 M150 197 V200 M350 197 V200"/>
        </g>
      </g>
    </pattern>
  </defs>

  <!-- ===== SKY ===== -->
  <g id="sky">
    <rect x="-900" y="-1250" width="3400" height="1900" fill="url(#skyGrad)"/>
    <g id="stars"></g>
    <g id="fixed-stars" fill="#fff2d4">
      <circle cx="762" cy="92" r="2.2" opacity=".85"/>
      <circle cx="1332" cy="176" r="2" opacity=".7"/>
      <circle cx="476" cy="248" r="1.8" opacity=".6"/>
      <path d="M 1044 118 l 3.2 9 9 3.2 -9 3.2 -3.2 9 -3.2 -9 -9 -3.2 9 -3.2 z" opacity=".75"/>
      <path d="M 262 96 l 2.6 7.2 7.2 2.6 -7.2 2.6 -2.6 7.2 -2.6 -7.2 -7.2 -2.6 7.2 -2.6 z" opacity=".65"/>
    </g>

    <!-- sun -->
    <g id="sun">
      <circle cx="1150" cy="552" r="360" fill="url(#sunHalo)"/>
      <circle cx="1150" cy="548" r="194" fill="none" stroke="#ffe1a3" stroke-width="1.6" opacity=".26"/>
      <circle cx="1150" cy="548" r="168" fill="none" stroke="#ffe1a3" stroke-width="1.2" opacity=".2"/>
      <circle cx="1150" cy="548" r="142" fill="url(#sunGrad)"/>
      <path d="M 1034 604 C 1092 592 1208 592 1266 604" fill="none" stroke="#ff8a5d" stroke-width="4" opacity=".3" stroke-linecap="round"/>
    </g>

    <!-- clouds -->
    <g id="clouds">
      <g class="cloud cloud-e" opacity=".62">
        <rect x="-250" y="212" width="250" height="24" rx="12" fill="#4a2a72"/>
        <rect x="-152" y="198" width="118" height="28" rx="14" fill="#4a2a72"/>
      </g>
      <g class="cloud cloud-a">
        <g fill="#ff9d80" opacity=".42">
          <rect x="128" y="196" width="322" height="12" rx="6"/>
          <rect x="190" y="206" width="180" height="8" rx="4"/>
        </g>
        <g fill="#3d2466">
          <rect x="104" y="174" width="368" height="28" rx="14"/>
          <rect x="168" y="154" width="188" height="34" rx="17"/>
          <rect x="224" y="136" width="92" height="38" rx="19"/>
          <rect x="330" y="164" width="96" height="26" rx="13"/>
          <rect x="68" y="190" width="140" height="12" rx="6" opacity=".75"/>
        </g>
      </g>
      <g class="cloud cloud-b">
        <g fill="#ff9a7e" opacity=".34">
          <rect x="632" y="124" width="238" height="8" rx="4"/>
        </g>
        <g fill="#4c2b72" opacity=".92">
          <rect x="612" y="98" width="278" height="24" rx="12"/>
          <rect x="672" y="82" width="132" height="28" rx="14"/>
          <rect x="762" y="88" width="94" height="22" rx="11"/>
        </g>
      </g>
      <g class="cloud cloud-c">
        <g fill="#ffd28a" opacity=".55">
          <rect x="1262" y="338" width="250" height="10" rx="5"/>
        </g>
        <g fill="#f27f76">
          <rect x="1214" y="292" width="330" height="30" rx="15"/>
          <rect x="1272" y="270" width="168" height="34" rx="17"/>
          <rect x="1344" y="250" width="104" height="34" rx="17"/>
          <rect x="1184" y="314" width="140" height="14" rx="7" fill="#ff9c82" opacity=".75"/>
        </g>
      </g>
      <g class="cloud cloud-d" opacity=".8">
        <rect x="30" y="428" width="330" height="24" rx="12" fill="#a84676"/>
        <rect x="88" y="412" width="156" height="28" rx="14" fill="#a84676"/>
        <rect x="18" y="446" width="210" height="9" rx="4.5" fill="#ff9c82" opacity=".6"/>
      </g>
      <g class="cloud cloud-f">
        <rect x="1016" y="498" width="268" height="13" rx="6.5" fill="#ffb27d" opacity=".62"/>
        <rect x="1094" y="486" width="132" height="16" rx="8" fill="#ffe1a3" opacity=".5"/>
        <rect x="1484" y="196" width="184" height="20" rx="10" fill="#ff9c82" opacity=".42"/>
        <rect x="1548" y="184" width="86" height="22" rx="11" fill="#ffb594" opacity=".36"/>
      </g>
      <g class="cloud cloud-e" opacity=".5">
        <rect x="1722" y="258" width="270" height="24" rx="12" fill="#4d2b73"/>
        <rect x="1806" y="240" width="134" height="28" rx="14" fill="#4d2b73"/>
        <rect x="1748" y="282" width="190" height="9" rx="4.5" fill="#ff9f82" opacity=".5"/>
      </g>
    </g>

    <g id="gulls" fill="none" stroke="#ffe8d0" stroke-width="3.2" stroke-linecap="round" opacity=".78">
      <path d="M 452 296 q 11 -11 22 0 q 11 -11 22 0"/>
      <path d="M 520 252 q 9 -9 18 0 q 9 -9 18 0" opacity=".8"/>
      <path d="M 566 292 q 8 -8 16 0 q 8 -8 16 0" opacity=".65"/>
      <path d="M 406 342 q 7 -7 14 0 q 7 -7 14 0" opacity=".55"/>
      <path d="M 1488 362 q 9 -9 18 0 q 9 -9 18 0" opacity=".6"/>
    </g>
  </g>

  <!-- ===== HEADLAND + LIGHTHOUSE ===== -->
  <g id="headland">
    <path d="M -900 622 L -900 548 C -780 522 -700 552 -620 540 C -540 528 -470 566 -380 556 C -300 548 -220 580 -120 560 C -40 544 30 540 92 548 C 140 530 192 524 240 548 C 286 570 334 584 404 622 Z" fill="#4a2767" opacity=".72"/>
    <path d="M -900 624 L -900 584 C -800 566 -740 592 -650 580 C -560 568 -470 598 -380 590 C -290 582 -200 604 -110 592 C -40 582 40 572 108 582 C 168 566 222 582 286 596 C 338 606 384 614 428 624 Z" fill="#2c1a52"/>
    <!-- lighthouse beam -->
    <g class="beam">
      <path d="M 168 449 L 664 332 L 664 560 Z" fill="url(#beamGrad)" opacity=".46"/>
      <path d="M 168 449 L 612 416 L 612 478 Z" fill="url(#beamGrad)" opacity=".5"/>
      <animateTransform attributeName="transform" type="rotate" values="-10 168 449; 13 168 449; -10 168 449" dur="11s" calcMode="spline" keyTimes="0;.5;1" keySplines=".42 0 .58 1;.42 0 .58 1" repeatCount="indefinite"/>
    </g>
    <!-- tiny houses on the far cliff -->
    <g opacity=".9">
      <rect x="-120" y="566" width="28" height="24" fill="#3a2260"/>
      <path d="M -124 566 L -106 552 L -88 566 Z" fill="#8f3e6a"/>
      <rect x="-84" y="574" width="22" height="18" fill="#3a2260"/>
      <path d="M -88 574 L -73 562 L -58 574 Z" fill="#a04a6d"/>
      <rect x="36" y="576" width="24" height="18" fill="#3a2260"/>
      <path d="M 32 576 L 48 564 L 64 576 Z" fill="#8f3e6a"/>
      <rect x="68" y="570" width="16" height="24" fill="#3a2260"/>
      <path d="M 64 570 L 76 558 L 88 570 Z" fill="#9c446c"/>
      <circle cx="202" cy="556" r="17" fill="#28174d"/>
      <rect x="200" y="562" width="4" height="18" fill="#28174d"/>
      <circle cx="226" cy="566" r="12" fill="#28174d"/>
      <circle cx="60" cy="574" r="12" fill="#241547"/>
      <rect x="58" y="578" width="4" height="16" fill="#241547"/>
    </g>
    <!-- lighthouse -->
    <g id="lighthouse">
      <clipPath id="lighthouseClip">
        <path d="M 152 542 L 159 459 L 177 459 L 184 542 Z"/>
      </clipPath>
      <path d="M 152 542 L 159 459 L 177 459 L 184 542 Z" fill="#ffe9c9"/>
      <g clip-path="url(#lighthouseClip)" fill="#e24f60">
        <rect x="144" y="474" width="52" height="11"/>
        <rect x="144" y="500" width="52" height="12"/>
        <rect x="144" y="526" width="52" height="12"/>
      </g>
      <path d="M 155 460 L 181 460 L 179 448 L 157 448 Z" fill="#2a1a4e"/>
      <rect x="160" y="440" width="16" height="10" rx="2" fill="#ffe08a"/>
      <rect x="153" y="436" width="30" height="5" rx="2.5" fill="#2a1a4e"/>
      <path d="M 158 436 L 168 420 L 178 436 Z" fill="#d94c5e"/>
      <circle cx="168" cy="419" r="3" fill="#ffd166"/>
      <rect x="148" y="540" width="40" height="5" rx="2.5" fill="#201342"/>
    </g>
    <!-- sailboat on the horizon -->
    <g transform="translate(1288 600)" opacity=".9">
      <path d="M 0 16 L 34 16 L 28 22 L 6 22 Z" fill="#231443"/>
      <path d="M 17 16 L 17 -22 L 34 12 Z" fill="#ffe1b8" opacity=".9"/>
      <path d="M 14 16 L 14 -13 L 1 12 Z" fill="#f28c79" opacity=".85"/>
      <path d="M 17 -24 L 17 16" stroke="#231443" stroke-width="2"/>
    </g>
    <!-- rocks -->
    <g fill="#1f1645">
      <path d="M 1420 624 C 1432 604 1458 602 1474 616 C 1484 620 1490 622 1496 624 Z"/>
      <path d="M 1494 624 C 1504 610 1520 610 1530 624 Z"/>
      <path d="M 706 624 C 716 612 734 612 744 624 Z" opacity=".8"/>
    </g>
  </g>

  <!-- ===== SEA ===== -->
  <g id="sea">
    <rect x="-900" y="620" width="3400" height="200" fill="url(#seaGrad)"/>
    <rect x="-900" y="618" width="3400" height="4" fill="url(#horizonGlow)"/>
    <ellipse cx="1150" cy="700" rx="360" ry="110" fill="#ff8c72" opacity=".14" filter="url(#softBlur)"/>
    <rect x="-900" y="626" width="3400" height="70" fill="url(#waveFarPattern)"/>
    <rect x="-900" y="690" width="3400" height="62" fill="url(#waveMidPattern)"/>
    <rect x="-900" y="748" width="3400" height="66" fill="url(#waveNearPattern)"/>
    <!-- sun path glitter -->
    <g id="glints" fill="#ffd793">
      <ellipse class="glint" cx="1150" cy="629" rx="98" ry="3.4" fill="#fff0c2" style="--dur:2.4s;--delay:-.2s"/>
      <ellipse class="glint" cx="1150" cy="639" rx="128" ry="3.2" style="--dur:3.1s;--delay:-1.4s"/>
      <ellipse class="glint" cx="1150" cy="651" rx="92" ry="3" fill="#ffc68a" style="--dur:2.7s;--delay:-.8s"/>
      <ellipse class="glint" cx="1150" cy="665" rx="136" ry="3.2" fill="#ffbd88" style="--dur:3.4s;--delay:-2s"/>
      <ellipse class="glint" cx="1150" cy="681" rx="104" ry="2.8" fill="#ffb18d" style="--dur:2.5s;--delay:-1.1s"/>
      <ellipse class="glint" cx="1150" cy="699" rx="146" ry="3" fill="#ffc09a" style="--dur:3.2s;--delay:-.4s"/>
      <ellipse class="glint" cx="1150" cy="719" rx="114" ry="2.6" fill="#ffcfae" style="--dur:2.8s;--delay:-1.8s"/>
      <ellipse class="glint" cx="1150" cy="741" rx="156" ry="2.8" fill="#ffd3b6" style="--dur:3.6s;--delay:-.9s"/>
      <ellipse class="glint" cx="1150" cy="765" rx="124" ry="2.4" fill="#ffc4a6" style="--dur:2.6s;--delay:-2.3s"/>
      <ellipse class="glint" cx="1150" cy="789" rx="168" ry="2.4" fill="#ffdcc4" style="--dur:3.3s;--delay:-1.5s"/>
    </g>
    <!-- leaping fish -->
    <g transform="translate(1316 726)">
      <g class="leaping-fish">
        <path d="M -24 2 L -10 -2 C -2 -13 14 -19 30 -16 C 39 -14 45 -8 48 -1 C 44 6 38 11 28 13 C 12 15 -4 10 -11 4 L -24 11 L -19 2 L -25 -6 Z" fill="#a9f4ec" stroke="#1b1538" stroke-width="3.2" stroke-linejoin="round"/>
        <path d="M 8 -14 C 12 -21 20 -22 25 -18 C 21 -16 17 -13 14 -10 Z" fill="#5fcbd3" stroke="#1b1538" stroke-width="2.6" stroke-linejoin="round"/>
        <circle cx="34" cy="-5" r="2.7" fill="#1b1538"/>
        <path d="M 18 -4 C 21 0 20 5 16 8" fill="none" stroke="#1b1538" stroke-width="2" stroke-linecap="round" opacity=".6"/>
      </g>
    </g>
    <g fill="none" stroke="#ffe8d2" stroke-width="2.4" stroke-linecap="round">
      <ellipse class="splash" cx="1320" cy="728" rx="15" ry="4.5"/>
      <ellipse class="splash" cx="1332" cy="726" rx="20" ry="6" style="animation-delay:.12s"/>
    </g>
  </g>

  <!-- ===== BOARDWALK ===== -->
  <g id="boardwalk">
    <rect x="-900" y="798" width="3400" height="1120" fill="url(#boardGrad)"/>
    <ellipse cx="1100" cy="836" rx="460" ry="44" fill="#ff7f6d" opacity=".17" filter="url(#softBlur)"/>
    <rect x="-900" y="798" width="3400" height="7" fill="#ffbe82" opacity=".85"/>
    <rect x="-900" y="805" width="3400" height="10" fill="#190f30" opacity=".45"/>
    <rect x="-900" y="812" width="3400" height="1100" fill="url(#plankPattern)"/>
    <ellipse cx="792" cy="807" rx="272" ry="15" fill="#070516" opacity=".6" filter="url(#softBlur)"/>
  </g>

  <!-- speed lines behind rider -->
  <g id="speed-lines" fill="none" stroke-linecap="round">
    <path class="whoosh" d="M 448 690 H 520" stroke="#ffe4c4" stroke-width="4" style="animation-delay:-.2s"/>
    <path class="whoosh" d="M 392 734 H 486" stroke="#ff9b84" stroke-width="5" style="animation-delay:-.9s"/>
    <path class="whoosh" d="M 456 776 H 528" stroke="#fff0d8" stroke-width="3.5" style="animation-delay:-1.4s"/>
    <path class="whoosh" d="M 342 704 H 398" stroke="#ffd166" stroke-width="4" style="animation-delay:-1.7s"/>
  </g>

  <!-- ===== RIDER ===== -->
  <g id="rider">
    <!-- tail feathers -->
    <g id="tail">
      <g fill="url(#bodyGrad)" stroke="#1b1538" stroke-width="5" stroke-linejoin="round">
        <path d="M 660 414 C 632 394 608 378 582 376 C 592 398 624 420 656 432 Z"/>
        <path d="M 656 426 C 618 402 578 388 546 398 C 566 426 610 446 652 450 Z"/>
        <path d="M 650 448 C 610 446 576 448 552 468 C 584 482 624 478 658 466 Z"/>
      </g>
      <path d="M 630 424 C 606 412 586 404 566 402 M 626 438 C 600 432 578 432 560 440" fill="none" stroke="#d8a78b" stroke-width="2.8" stroke-linecap="round" opacity=".65"/>
      <animateTransform attributeName="transform" type="rotate" values="-2.5 652 442; 2.8 652 442; -2.5 652 442" dur="1.9s" calcMode="spline" keyTimes="0;.5;1" keySplines=".42 0 .58 1;.42 0 .58 1" repeatCount="indefinite"/>
    </g>

    <!-- scarf ribbons (behind the rider) -->
    <g id="scarf-tails" stroke="#1b1538" stroke-width="4.6" stroke-linejoin="round">
      <path fill="url(#scarfGrad)" d="M 826 320 C 792 296 760 328 722 308 C 690 290 662 308 624 294 L 618 318 C 658 334 690 314 724 332 C 760 352 794 322 830 338 Z">
        <animate attributeName="d" dur="1.9s" calcMode="spline" keyTimes="0;.5;1" keySplines=".42 0 .58 1;.42 0 .58 1" repeatCount="indefinite"
          values="M 826 320 C 792 296 760 328 722 308 C 690 290 662 308 624 294 L 618 318 C 658 334 690 314 724 332 C 760 352 794 322 830 338 Z;
                  M 826 320 C 792 304 760 300 722 316 C 690 328 660 300 624 312 L 630 336 C 664 324 692 346 724 340 C 760 332 794 330 830 338 Z;
                  M 826 320 C 792 296 760 328 722 308 C 690 290 662 308 624 294 L 618 318 C 658 334 690 314 724 332 C 760 352 794 322 830 338 Z"/>
      </path>
      <path fill="url(#scarfGrad)" d="M 828 334 C 800 338 778 360 744 346 C 716 335 694 350 662 338 L 658 360 C 692 374 716 360 746 372 C 782 386 806 358 832 350 Z">
        <animate attributeName="d" dur="2.25s" calcMode="spline" keyTimes="0;.5;1" keySplines=".42 0 .58 1;.42 0 .58 1" repeatCount="indefinite"
          values="M 828 334 C 800 338 778 360 744 346 C 716 335 694 350 662 338 L 658 360 C 692 374 716 360 746 372 C 782 386 806 358 832 350 Z;
                  M 828 334 C 800 340 778 348 744 356 C 716 362 694 348 662 354 L 666 376 C 694 370 720 386 746 376 C 782 362 806 360 832 350 Z;
                  M 828 334 C 800 338 778 360 744 346 C 716 335 694 350 662 338 L 658 360 C 692 374 716 360 746 372 C 782 386 806 358 832 350 Z"/>
      </path>
    </g>

    <!-- far-side leg & pedal (behind the bicycle) -->
    <g id="leg-left-group" fill="none" stroke-linecap="round" stroke-linejoin="round">
      <path id="leg-left-outline" d="M 730 518 L 838 600 L 742 683" stroke="#1b1538" stroke-width="24"/>
      <path id="leg-left-fill" d="M 730 518 L 838 600 L 742 683" stroke="#dc7238" stroke-width="14"/>
    </g>
    <circle id="knee-left" cx="838" cy="600" r="9.6" fill="#dc7238" stroke="#1b1538" stroke-width="4.5"/>
    <g id="pedal-left" transform="translate(744 698)">
      <rect x="-25" y="-5" width="50" height="11" rx="5.5" fill="#1b1538"/>
      <rect x="-18" y="-2.2" width="36" height="2.8" rx="1.4" fill="#b9853e"/>
      <path d="M -14 -6 C -16 -14 -8 -18 0 -17 C 8 -16 16 -15 24 -12 C 31 -10 33 -6 29 -5 L 8 -5 C 2 -5 -4 -4 -12 -4 Z" fill="#d96c35" stroke="#1b1538" stroke-width="4.5" stroke-linejoin="round"/>
      <path d="M -1 -15 L 12 -13 M 2 -10 L 15 -7" fill="none" stroke="#a64a28" stroke-width="2.4" stroke-linecap="round" opacity=".8"/>
    </g>

    <!-- wheels -->
    <g id="wheel-rear">
      <circle cx="618" cy="688" r="110" fill="none" stroke="#1b1538" stroke-width="16"/>
      <circle cx="618" cy="688" r="110" fill="none" stroke="#44346e" stroke-width="16" stroke-linecap="round" stroke-dasharray="92 600" transform="rotate(-128 618 688)" opacity=".7"/>
      <g stroke="#ffeccf" stroke-width="2" opacity=".85">
        <line x1="618" y1="596" x2="618" y2="780"/>
        <line x1="618" y1="596" x2="618" y2="780" transform="rotate(30 618 688)"/>
        <line x1="618" y1="596" x2="618" y2="780" transform="rotate(60 618 688)"/>
        <line x1="618" y1="596" x2="618" y2="780" transform="rotate(90 618 688)"/>
        <line x1="618" y1="596" x2="618" y2="780" transform="rotate(120 618 688)"/>
        <line x1="618" y1="596" x2="618" y2="780" transform="rotate(150 618 688)"/>
      </g>
      <circle cx="618" cy="688" r="96" fill="none" stroke="#ffd166" stroke-width="7"/>
      <circle cx="618" cy="688" r="96" fill="none" stroke="#fff2c2" stroke-width="2" opacity=".8"/>
      <g transform="rotate(24 618 688)">
        <rect x="611" y="604" width="14" height="28" rx="7" fill="#ff7b6b" stroke="#fff3d6" stroke-width="2.5"/>
      </g>
      <circle cx="618" cy="688" r="14" fill="#ffd166" stroke="#1b1538" stroke-width="5"/>
      <circle cx="618" cy="688" r="4.5" fill="#1b1538"/>
    </g>
    <g id="wheel-front">
      <circle cx="972" cy="688" r="110" fill="none" stroke="#1b1538" stroke-width="16"/>
      <circle cx="972" cy="688" r="110" fill="none" stroke="#44346e" stroke-width="16" stroke-linecap="round" stroke-dasharray="92 600" transform="rotate(-128 972 688)" opacity=".7"/>
      <g stroke="#ffeccf" stroke-width="2" opacity=".85">
        <line x1="972" y1="596" x2="972" y2="780"/>
        <line x1="972" y1="596" x2="972" y2="780" transform="rotate(30 972 688)"/>
        <line x1="972" y1="596" x2="972" y2="780" transform="rotate(60 972 688)"/>
        <line x1="972" y1="596" x2="972" y2="780" transform="rotate(90 972 688)"/>
        <line x1="972" y1="596" x2="972" y2="780" transform="rotate(120 972 688)"/>
        <line x1="972" y1="596" x2="972" y2="780" transform="rotate(150 972 688)"/>
      </g>
      <circle cx="972" cy="688" r="96" fill="none" stroke="#ffd166" stroke-width="7"/>
      <circle cx="972" cy="688" r="96" fill="none" stroke="#fff2c2" stroke-width="2" opacity=".8"/>
      <g transform="rotate(24 972 688)">
        <rect x="965" y="604" width="14" height="28" rx="7" fill="#ff7b6b" stroke="#fff3d6" stroke-width="2.5"/>
      </g>
      <circle cx="972" cy="688" r="14" fill="#ffd166" stroke="#1b1538" stroke-width="5"/>
      <circle cx="972" cy="688" r="4.5" fill="#1b1538"/>
    </g>

    <!-- fenders -->
    <g fill="none" stroke-linecap="round">
      <path d="M 496.3 648.4 A 128 128 0 0 1 739.7 648.4" stroke="#1b1538" stroke-width="15"/>
      <path d="M 496.3 648.4 A 128 128 0 0 1 739.7 648.4" stroke="#ffe5b6" stroke-width="8"/>
      <path d="M 856 633.9 A 128 128 0 0 1 1092.3 644.2" stroke="#1b1538" stroke-width="15"/>
      <path d="M 856 633.9 A 128 128 0 0 1 1092.3 644.2" stroke="#ffe5b6" stroke-width="8"/>
    </g>

    <!-- frame -->
    <g fill="none" stroke-linecap="round" stroke-linejoin="round">
      <g stroke="#1b1538" stroke-width="20">
        <path d="M 786 698 L 618 688"/>
        <path d="M 722 548 L 618 688"/>
        <path d="M 786 698 L 722 544"/>
        <path d="M 726 551 L 897 538"/>
        <path d="M 786 698 L 916 592"/>
        <path d="M 900 523 L 920 598"/>
        <path d="M 920 598 C 929 634 947 668 972 688"/>
      </g>
      <g stroke="url(#frameGrad)" stroke-width="12">
        <path d="M 786 698 L 618 688"/>
        <path d="M 722 548 L 618 688"/>
        <path d="M 786 698 L 722 544"/>
        <path d="M 726 551 L 897 538"/>
        <path d="M 786 698 L 916 592"/>
        <path d="M 900 523 L 920 598"/>
        <path d="M 920 598 C 929 634 947 668 972 688"/>
      </g>
      <g stroke="#dcfff9" stroke-width="2.8" opacity=".55">
        <path d="M 744 547 L 882 537"/>
        <path d="M 806 684 L 902 604"/>
        <path d="M 735 566 L 768 654" opacity=".6"/>
        <path d="M 930 616 C 938 642 952 666 968 682" opacity=".5"/>
      </g>
    </g>

    <!-- seat post, stem & handlebar -->
    <g fill="none" stroke-linecap="round">
      <path d="M 722 548 L 711 504" stroke="#1b1538" stroke-width="13"/>
      <path d="M 722 548 L 711 504" stroke="#f0e3cf" stroke-width="6.2"/>
      <path d="M 900 523 L 893 487" stroke="#1b1538" stroke-width="14"/>
      <path d="M 900 523 L 893 487" stroke="#f0e3cf" stroke-width="6.8"/>
      <path d="M 893 487 C 908 474 934 476 962 498" stroke="#1b1538" stroke-width="15"/>
      <path d="M 893 487 C 908 474 934 476 962 498" stroke="#f4e7d0" stroke-width="8"/>
    </g>
    <g id="bell">
      <circle cx="908" cy="474" r="8.5" fill="#ffd166" stroke="#1b1538" stroke-width="4"/>
      <circle cx="905.6" cy="471.6" r="2.2" fill="#fff6d8" opacity=".85"/>
    </g>

    <!-- chain & crankset -->
    <g fill="none" stroke-linecap="round">
      <path d="M 618 675 L 786 668" stroke="#1b1538" stroke-width="5"/>
      <path d="M 618 701 L 786 728" stroke="#1b1538" stroke-width="5"/>
      <path d="M 618 675 L 786 668" stroke="#9d8ec6" stroke-width="1.8" stroke-dasharray="4 5" opacity=".7"/>
      <path d="M 618 701 L 786 728" stroke="#9d8ec6" stroke-width="1.8" stroke-dasharray="4 5" opacity=".7"/>
    </g>
    <g id="crank">
      <line x1="786" y1="698" x2="744" y2="698" stroke="#1b1538" stroke-width="11" stroke-linecap="round"/>
      <line x1="786" y1="698" x2="744" y2="698" stroke="#c08b3a" stroke-width="5" stroke-linecap="round"/>
      <circle cx="786" cy="698" r="32" fill="#1b1538"/>
      <circle cx="786" cy="698" r="25.5" fill="none" stroke="#ffd166" stroke-width="5"/>
      <g stroke="#ffd166" stroke-width="4" stroke-linecap="round">
        <line x1="786" y1="698" x2="809" y2="686"/>
        <line x1="786" y1="698" x2="809" y2="710"/>
        <line x1="786" y1="698" x2="786" y2="673"/>
        <line x1="786" y1="698" x2="763" y2="686"/>
        <line x1="786" y1="698" x2="763" y2="710"/>
      </g>
      <line x1="786" y1="698" x2="828" y2="698" stroke="#1b1538" stroke-width="12" stroke-linecap="round"/>
      <line x1="786" y1="698" x2="828" y2="698" stroke="#ffd166" stroke-width="6" stroke-linecap="round"/>
      <circle cx="786" cy="698" r="9" fill="#ffd166" stroke="#1b1538" stroke-width="3.5"/>
    </g>

    <!-- saddle -->
    <g id="saddle">
      <path d="M 682 518 L 680 529 M 692 517 L 690 531 M 702 516 L 700 532" fill="none" stroke="#1b1538" stroke-width="4" stroke-linecap="round" opacity=".8"/>
      <path d="M 662 501 C 668 489 696 487 720 492 C 748 496 780 493 800 502 C 806 506 801 514 790 514 C 756 514 714 516 678 517 C 664 517 656 509 662 501 Z" fill="url(#leatherGrad)" stroke="#1b1538" stroke-width="4.8" stroke-linejoin="round"/>
      <path d="M 676 502 C 704 496 736 500 768 504" fill="none" stroke="#ffd29a" stroke-width="3" stroke-linecap="round" opacity=".55"/>
      <circle cx="672" cy="510" r="2.8" fill="#ffe1a3"/>
      <circle cx="792" cy="507" r="2.8" fill="#ffe1a3"/>
    </g>

    <!-- ===== PELICAN ===== -->
    <g id="pelican-upper">
      <!-- neck -->
      <path d="M 842 396 C 846 358 862 326 902 306" fill="none" stroke="#1b1538" stroke-width="74" stroke-linecap="round"/>
      <path d="M 842 396 C 846 358 862 326 902 306" fill="none" stroke="#fff2df" stroke-width="64" stroke-linecap="round"/>

      <!-- body -->
      <path d="M 640 458 C 630 400 676 346 750 338 C 820 330 876 372 882 430 C 886 478 842 518 778 532 C 724 544 660 508 640 458 Z" fill="url(#bodyGrad)" stroke="#1b1538" stroke-width="5.5" stroke-linejoin="round"/>
      <g fill="none" stroke="#dba98c" stroke-width="3" stroke-linecap="round" opacity=".55">
        <path d="M 676 486 C 700 508 736 520 768 520"/>
        <path d="M 692 470 C 712 492 742 504 772 506"/>
        <path d="M 666 462 C 684 482 708 496 730 502"/>
      </g>

      <!-- near wing reaching the handlebar -->
      <path d="M 788 382 C 832 386 892 420 946 474 C 958 486 958 502 944 505 C 900 498 850 480 806 450 C 774 428 762 396 788 382 Z" fill="url(#wingGrad)" stroke="#1b1538" stroke-width="5.5" stroke-linejoin="round"/>
      <g fill="none" stroke="#d6a489" stroke-width="3" stroke-linecap="round" opacity=".7">
        <path d="M 802 401 C 834 415 874 441 910 469"/>
        <path d="M 794 421 C 822 437 852 457 886 479"/>
      </g>
      <g fill="none" stroke="#1b1538" stroke-width="3.2" stroke-linecap="round" opacity=".85">
        <path d="M 932 487 C 940 492 944 498 940 505"/>
        <path d="M 922 492 C 929 496 932 501 930 505"/>
      </g>
      <!-- handlebar grip sits in front of the wing tip -->
      <g fill="none" stroke-linecap="round">
        <path d="M 945 485 L 969 504" stroke="#1b1538" stroke-width="18"/>
        <path d="M 945 485 L 969 504" stroke="#a25c3f" stroke-width="11"/>
        <path d="M 951 487 L 963 496" stroke="#e2a47d" stroke-width="3" opacity=".5"/>
      </g>

      <!-- head -->
      <ellipse cx="912" cy="294" rx="50" ry="46" fill="#fff3e0" stroke="#1b1538" stroke-width="5.5"/>
      <!-- eye -->
      <circle cx="926" cy="296" r="12" fill="#fffdf5" stroke="#1b1538" stroke-width="3.8"/>
      <circle cx="930" cy="297" r="6.4" fill="#1b1538"/>
      <circle cx="932" cy="294.4" r="2.3" fill="#ffffff"/>
      <path d="M 916 283 C 922 279 931 279 938 283" fill="none" stroke="#1b1538" stroke-width="3.8" stroke-linecap="round"/>

      <!-- cycling cap -->
      <path d="M 869 277 C 871 247 893 231 920 232 C 944 233 957 250 958 272 C 932 262 898 264 869 277 Z" fill="url(#capGrad)" stroke="#1b1538" stroke-width="5" stroke-linejoin="round"/>
      <path d="M 880 262 C 898 248 930 243 952 258" fill="none" stroke="#fff1d6" stroke-width="6" stroke-linecap="round" opacity=".9"/>
      <circle cx="920" cy="230" r="5.5" fill="#ffd166" stroke="#1b1538" stroke-width="4"/>
      <path d="M 946 267 C 966 262 988 267 1003 279 C 986 286 962 284 948 277 Z" fill="#0e9cad" stroke="#1b1538" stroke-width="5" stroke-linejoin="round"/>
      <path d="M 956 272 C 968 270 982 272 992 277" fill="none" stroke="#7ff0e2" stroke-width="2.6" stroke-linecap="round" opacity=".7"/>

      <!-- throat pouch -->
      <path d="M 944 304 C 1016 310 1102 322 1152 338 C 1146 368 1120 402 1078 422 C 1036 442 988 440 958 414 C 936 392 930 334 944 304 Z" fill="url(#pouchGrad)" stroke="#1b1538" stroke-width="5.5" stroke-linejoin="round"/>
      <g fill="none" stroke-linecap="round">
        <path d="M 962 326 C 992 342 1012 376 1044 406" stroke="#d8563e" stroke-width="3" opacity=".34"/>
        <path d="M 990 321 C 1018 338 1042 370 1078 395" stroke="#d8563e" stroke-width="3" opacity=".28"/>
        <path d="M 1084 333 C 1074 358 1056 382 1028 402" stroke="#d8563e" stroke-width="3" opacity=".28"/>
        <path d="M 962 320 C 1016 332 1068 344 1110 360" stroke="#ffe59e" stroke-width="5" opacity=".5"/>
        <path d="M 1018 416 C 1038 426 1060 426 1080 416" stroke="#ffe1a0" stroke-width="4" opacity=".3"/>
      </g>

      <!-- upper bill -->
      <path d="M 940 276 C 996 270 1088 292 1150 320 C 1166 328 1174 342 1164 354 C 1156 362 1144 356 1136 348 C 1128 342 1110 338 1090 334 C 1036 326 986 320 944 314 C 936 302 934 286 940 276 Z" fill="url(#billGrad)" stroke="#1b1538" stroke-width="5.5" stroke-linejoin="round"/>
      <g fill="none" stroke-linecap="round">
        <path d="M 968 281 C 1022 281 1082 297 1132 319" stroke="#fff3c4" stroke-width="4" opacity=".65"/>
        <path d="M 974 291 C 984 290 994 292 1002 296" stroke="#1b1538" stroke-width="3.6" opacity=".7"/>
      </g>

      <ellipse cx="909" cy="318" rx="11" ry="5.5" fill="#ff9b7a" opacity=".4"/>

      <!-- scarf wrap + knot -->
      <g transform="translate(858 345) rotate(32)">
        <rect x="-40" y="-16" width="80" height="32" rx="16" fill="url(#scarfGrad)" stroke="#1b1538" stroke-width="5.5"/>
        <path d="M -15 -11 V 11 M 15 -11 V 11" fill="none" stroke="#fff1d6" stroke-width="4.5" stroke-linecap="round" opacity=".85"/>
      </g>
      <g transform="translate(824 338) rotate(28)">
        <rect x="-17" y="-14" width="34" height="28" rx="12" fill="#ff5b78" stroke="#1b1538" stroke-width="5"/>
        <path d="M -7 -8 C -2 -2 2 2 7 8" fill="none" stroke="#ffd7c4" stroke-width="3" stroke-linecap="round" opacity=".65"/>
      </g>
    </g>

    <!-- basket, fish & front bracket (in front of the pelican) -->
    <g id="basket">
      <g fill="none" stroke-linecap="round">
        <path d="M 966 501 L 990 487" stroke="#1b1538" stroke-width="11"/>
        <path d="M 966 501 L 990 487" stroke="#f0e3cf" stroke-width="5.5"/>
        <path d="M 914 562 L 1003 532" stroke="#1b1538" stroke-width="11"/>
        <path d="M 914 562 L 1003 532" stroke="#f0e3cf" stroke-width="5.5"/>
      </g>
      <g id="basket-fish">
        <path d="M 1038 488 C 1030 468 1038 449 1054 438 C 1062 432 1074 432 1082 439 C 1088 448 1083 459 1072 465 C 1064 470 1058 477 1056 488 Z" fill="url(#fishGrad)" stroke="#1b1538" stroke-width="5" stroke-linejoin="round"/>
        <path d="M 1052 447 C 1046 439 1046 430 1051 424 C 1057 430 1061 434 1066 437 Z" fill="#49bfc9" stroke="#1b1538" stroke-width="4" stroke-linejoin="round"/>
        <path d="M 1054 464 C 1044 460 1037 465 1033 474 C 1041 474 1048 472 1054 469 Z" fill="#49bfc9" stroke="#1b1538" stroke-width="4" stroke-linejoin="round"/>
        <circle cx="1070" cy="449" r="4.6" fill="#1b1538"/>
        <circle cx="1071.6" cy="447.5" r="1.6" fill="#ffffff"/>
        <path d="M 1081 451 C 1078 456 1074 460 1069 462" fill="none" stroke="#1b1538" stroke-width="3" stroke-linecap="round"/>
        <animateTransform attributeName="transform" type="rotate" values="-3 1048 486; 3.5 1048 486; -3 1048 486" dur="2.4s" calcMode="spline" keyTimes="0;.5;1" keySplines=".42 0 .58 1;.42 0 .58 1" repeatCount="indefinite"/>
      </g>
      <g clip-path="url(#basketClip)">
        <rect x="976" y="478" width="116" height="72" fill="url(#basketGrad)"/>
        <g fill="none" stroke-linecap="round">
          <path d="M 982 500 C 1018 506 1050 506 1084 500" stroke="#7c442c" stroke-width="3" opacity=".55"/>
          <path d="M 986 520 C 1018 526 1048 526 1078 520" stroke="#7c442c" stroke-width="3" opacity=".55"/>
          <path d="M 994 538 C 1020 543 1046 543 1070 538" stroke="#7c442c" stroke-width="3" opacity=".55"/>
          <path d="M 1000 478 L 1016 548 M 1026 478 L 1032 548 M 1052 478 L 1048 548 M 1076 478 L 1064 548" stroke="#ffe0ac" stroke-width="2.5" opacity=".3"/>
        </g>
      </g>
      <path d="M 980 480 L 1086 480 L 1064 534 C 1062 541 1057 545 1049 545 L 1016 545 C 1008 545 1004 541 1001 534 Z" fill="none" stroke="#1b1538" stroke-width="5" stroke-linejoin="round"/>
      <rect x="976" y="468" width="114" height="16" rx="8" fill="#ffcf8a" stroke="#1b1538" stroke-width="5"/>
      <path d="M 986 473 H 1066" fill="none" stroke="#fff1cf" stroke-width="2.6" stroke-linecap="round" opacity=".75"/>
    </g>

    <!-- near-side leg & pedal -->
    <g id="leg-right-group" fill="none" stroke-linecap="round" stroke-linejoin="round">
      <path id="leg-right-outline" d="M 748 518 L 850 552 L 826 683" stroke="#1b1538" stroke-width="24"/>
      <path id="leg-right-fill" d="M 748 518 L 850 552 L 826 683" stroke="#ff9a48" stroke-width="14"/>
    </g>
    <circle id="knee-right" cx="850" cy="552" r="9.6" fill="#ff9a48" stroke="#1b1538" stroke-width="4.5"/>
    <g id="pedal-right" transform="translate(828 698)">
      <rect x="-25" y="-5" width="50" height="11" rx="5.5" fill="#1b1538"/>
      <rect x="-18" y="-2.2" width="36" height="2.8" rx="1.4" fill="#ffd166"/>
      <path d="M -14 -6 C -16 -14 -8 -18 0 -17 C 8 -16 16 -15 24 -12 C 31 -10 33 -6 29 -5 L 8 -5 C 2 -5 -4 -4 -12 -4 Z" fill="#ff9a48" stroke="#1b1538" stroke-width="4.5" stroke-linejoin="round"/>
      <path d="M -1 -15 L 12 -13 M 2 -10 L 15 -7" fill="none" stroke="#c75d2e" stroke-width="2.4" stroke-linecap="round" opacity=".85"/>
    </g>
  </g>

  <!-- ===== FOREGROUND ===== -->
  <g id="foreground">
    <g id="flora-left">
      <g class="reed-l">
        <path d="M -20 1005 C 10 918 38 866 96 832 C 86 892 64 952 48 1005 Z" fill="#150d2e"/>
        <path d="M 34 1005 C 54 940 88 890 148 862 C 132 912 108 960 88 1005 Z" fill="#1c1138"/>
        <path d="M 84 1005 C 96 930 128 874 190 842 C 172 894 146 952 128 1005 Z" fill="#120b27"/>
        <path d="M 90 1005 C 96 916 114 846 164 786" fill="none" stroke="#100a24" stroke-width="8" stroke-linecap="round"/>
        <path d="M 132 1005 C 146 934 176 882 228 846" fill="none" stroke="#140c2b" stroke-width="7" stroke-linecap="round"/>
        <path d="M 164 786 C 182 782 202 794 214 814 C 194 812 176 802 164 786 Z" fill="#100a24"/>
        <path d="M 228 846 C 244 840 262 850 272 868 C 254 866 238 858 228 846 Z" fill="#140c2b"/>
        <path d="M 54 1005 C 54 940 68 884 98 838" fill="none" stroke="#1f143f" stroke-width="3.5" stroke-linecap="round" opacity=".8"/>
        <path d="M 110 900 C 130 884 154 878 178 884" fill="none" stroke="#ff8d78" stroke-width="2.4" stroke-linecap="round" opacity=".4"/>
      </g>
      <g class="reed-r">
        <path d="M -10 1005 C 2 950 14 910 34 878 C 32 926 28 970 26 1005 Z" fill="#221541"/>
        <path d="M 156 1005 C 178 956 206 924 248 906 C 232 944 214 978 198 1005 Z" fill="#190f34"/>
        <path d="M 176 1005 C 190 950 220 902 264 874" fill="none" stroke="#170e31" stroke-width="5.5" stroke-linecap="round"/>
        <path d="M 264 874 C 280 870 294 878 302 892 C 286 892 274 884 264 874 Z" fill="#170e31"/>
      </g>
    </g>
    <g id="flora-right">
      <g class="reed-r">
        <path d="M 1626 1005 C 1596 926 1560 876 1500 844 C 1514 900 1538 958 1556 1005 Z" fill="#150d2e"/>
        <path d="M 1574 1005 C 1556 944 1522 896 1464 868 C 1480 918 1504 964 1524 1005 Z" fill="#1d123a"/>
        <path d="M 1528 1005 C 1518 934 1492 878 1438 844 C 1452 896 1472 954 1490 1005 Z" fill="#110a25"/>
        <path d="M 1602 1005 C 1588 920 1562 852 1518 798" fill="none" stroke="#100a24" stroke-width="7.5" stroke-linecap="round"/>
        <path d="M 1518 798 C 1500 796 1484 808 1474 828 C 1494 824 1510 814 1518 798 Z" fill="#100a24"/>
        <path d="M 1592 1005 C 1590 932 1578 882 1550 842" fill="none" stroke="#1f143f" stroke-width="3.2" stroke-linecap="round" opacity=".8"/>
        <path d="M 1548 902 C 1528 886 1506 882 1484 888" fill="none" stroke="#ff8d78" stroke-width="2.2" stroke-linecap="round" opacity=".38"/>
      </g>
      <g class="reed-l">
        <path d="M 1612 1005 C 1596 956 1574 922 1540 902 C 1556 940 1570 974 1580 1005 Z" fill="#221541"/>
        <path d="M 1454 1005 C 1474 960 1502 932 1542 916 C 1526 952 1508 980 1492 1005 Z" fill="#180f33"/>
      </g>
    </g>
    <!-- corner foliage for tall / portrait viewports -->
    <g id="flora-extra" display="none">
      <g id="extra-left">
        <g class="reed-l">
          <path d="M -30 14 C -14 -56 14 -128 78 -194 C 74 -118 52 -52 34 14 Z" fill="#150d2e"/>
          <path d="M 14 14 C 34 -48 68 -108 128 -148 C 112 -96 88 -42 64 14 Z" fill="#1c1138"/>
          <path d="M -2 14 C 4 -42 18 -94 46 -134 C 42 -84 32 -36 24 14 Z" fill="#221541"/>
          <path d="M 58 12 C 66 -62 86 -134 138 -204" fill="none" stroke="#100a24" stroke-width="8" stroke-linecap="round"/>
          <path d="M 138 -204 C 156 -212 176 -202 186 -180 C 166 -184 150 -192 138 -204 Z" fill="#100a24"/>
          <path d="M 118 -150 C 138 -160 160 -154 174 -138 C 154 -140 134 -142 118 -150 Z" fill="#170e31"/>
          <path d="M 70 -86 C 88 -102 110 -108 132 -104" fill="none" stroke="#ff8d78" stroke-width="2.6" stroke-linecap="round" opacity=".4"/>
          <circle cx="156" cy="-214" r="5" fill="#ffdf9e" class="ember" style="--dur:5.4s;--delay:-.8s;--dx:10px"/>
          <circle cx="30" cy="-166" r="3.4" fill="#ffd28a" class="ember" style="--dur:6.4s;--delay:-2.6s;--dx:-10px"/>
        </g>
      </g>
      <g id="extra-right">
        <g class="reed-r">
          <path d="M -30 14 C -14 -56 14 -128 78 -194 C 74 -118 52 -52 34 14 Z" fill="#150d2e"/>
          <path d="M 14 14 C 34 -48 68 -108 128 -148 C 112 -96 88 -42 64 14 Z" fill="#1c1138"/>
          <path d="M -2 14 C 4 -42 18 -94 46 -134 C 42 -84 32 -36 24 14 Z" fill="#221541"/>
          <path d="M 58 12 C 66 -62 86 -134 138 -204" fill="none" stroke="#100a24" stroke-width="8" stroke-linecap="round"/>
          <path d="M 138 -204 C 156 -212 176 -202 186 -180 C 166 -184 150 -192 138 -204 Z" fill="#100a24"/>
          <path d="M 118 -150 C 138 -160 160 -154 174 -138 C 154 -140 134 -142 118 -150 Z" fill="#170e31"/>
          <path d="M 70 -86 C 88 -102 110 -108 132 -104" fill="none" stroke="#ff8d78" stroke-width="2.6" stroke-linecap="round" opacity=".4"/>
          <circle cx="150" cy="-186" r="4.6" fill="#ffdf9e" class="ember" style="--dur:6s;--delay:-1.6s;--dx:10px"/>
        </g>
      </g>
    </g>
    <g id="embers" fill="#ffe0a0">
      <circle class="ember" cx="304" cy="788" r="5" style="--dur:5.6s;--delay:-1s;--dx:18px"/>
      <circle class="ember" cx="394" cy="862" r="3" style="--dur:7s;--delay:-3.2s;--dx:-14px"/>
      <circle class="ember" cx="238" cy="910" r="4" style="--dur:6.2s;--delay:-4.4s;--dx:12px"/>
      <circle class="ember" cx="486" cy="640" r="3.2" style="--dur:6.8s;--delay:-2.2s;--dx:16px"/>
      <circle class="ember" cx="1288" cy="858" r="4.4" style="--dur:5.8s;--delay:-.6s;--dx:-16px"/>
      <circle class="ember" cx="1396" cy="782" r="3" style="--dur:7.2s;--delay:-2.8s;--dx:14px"/>
      <circle class="ember" cx="1474" cy="900" r="3.6" style="--dur:6.4s;--delay:-4.8s;--dx:-12px"/>
      <circle class="ember" cx="1192" cy="760" r="2.6" style="--dur:6s;--delay:-1.8s;--dx:12px"/>
    </g>
  </g>

  <rect id="vignetteRect" x="0" y="0" width="1600" height="1000" fill="url(#vignetteGrad)" pointer-events="none"/>
</svg>

<section class="story" aria-labelledby="story-title">
  <div class="story__inner">
    <header class="masthead">
      <p class="masthead__kicker">黄昏 · 海滨木栈道</p>
      <h1 id="story-title">鹈鹕骑自行车</h1>
      <p class="masthead__sub">A pelican pedals into the last light.</p>
    </header>
    <div class="spread">
      <article class="essay">
        <p class="essay__lead">傍晚六点，海风把围巾吹成一条珊瑚色的波浪。一只鹈鹕蹬着青绿色单车，沿着海滨木栈道慢慢向前。</p>
        <p>它戴着一顶青色小帽，车篮里还探出一条圆眼睛的鱼。远处灯塔的光扫过天空，夕阳在海面拖出一条金色的路；轮子转得不紧不慢，好像这条栈道可以一直骑到夜里。</p>
        <h2>画面里正在发生什么</h2>
        <ul class="motion-list">
          <li><strong>车轮与踏板</strong><span>前后轮以 2.2 : 1 的齿比跟着曲柄转动；两条腿用两段式反向运动学实时解算，膝盖朝前，脚掌始终稳稳踩在踏板上。</span></li>
          <li><strong>海风与围巾</strong><span>珊瑚色围巾的两条飘带各自摆动，尾巴轻轻翘动，车篮里的鱼也时不时扭一下。</span></li>
          <li><strong>海面与灯塔</strong><span>三层海浪与木板接缝以不同速度向后掠过，太阳的倒影闪烁，远处灯塔光束来回扫动，还有一条鱼跃出水面。</span></li>
        </ul>
      </article>
      <aside class="dossier" aria-label="作品元数据">
        <h2>作品档案</h2>
        <dl>
          <div><dt>创建日期</dt><dd>2026-12-16</dd></div>
          <div><dt>使用模型</dt><dd>deepseek-v4.1-flash-free</dd></div>
          <div><dt>使用 Skill</dt><dd>frontend-design</dd></div>
          <div><dt>Agent 平台</dt><dd>OpenCode</dd></div>
        </dl>
        <p class="dossier__foot">单文件 HTML。插画、动画与版式全部内联，不引用任何外部字体、脚本、图片或网络资源。</p>
      </aside>
    </div>
  </div>
</section>

<script>
(() => {
  ''use strict'';
  const svg = document.getElementById(''scene'');
  const NS = ''http://www.w3.org/2000/svg'';
  const $ = (id) => document.getElementById(id);

  /* ---- stars across the extended sky ---- */
  function mulberry32(a) {
    return function () {
      a |= 0; a = a + 0x6D2B79F5 | 0;
      let t = Math.imul(a ^ a >>> 15, 1 | a);
      t = t + Math.imul(t ^ t >>> 7, 61 | t) ^ t;
      return ((t ^ t >>> 14) >>> 0) / 4294967296;
    };
  }
  const rnd = mulberry32(20261216);
  const starsGroup = $(''stars'');
  for (let i = 0; i < 130; i++) {
    const c = document.createElementNS(NS, ''circle'');
    const x = -760 + rnd() * 3120;
    const y = -1040 + rnd() * 1310;
    const fade = Math.max(0.1, Math.min(1, (240 - y) / 320));
    const r = 0.65 + rnd() * 1.35;
    c.setAttribute(''cx'', x.toFixed(1));
    c.setAttribute(''cy'', y.toFixed(1));
    c.setAttribute(''r'', r.toFixed(2));
    c.setAttribute(''fill'', rnd() > 0.82 ? ''#ffe3bd'' : ''#fff6e2'');
    c.setAttribute(''opacity'', (fade * (0.45 + rnd() * 0.5)).toFixed(2));
    c.setAttribute(''class'', ''twinkle'');
    c.style.setProperty(''--dur'', (2.2 + rnd() * 3.8).toFixed(2) + ''s'');
    c.style.setProperty(''--delay'', (-rnd() * 6).toFixed(2) + ''s'');
    starsGroup.appendChild(c);
  }

  /* ---- responsive viewBox: no dead space at any aspect ratio ---- */
  function fitScene() {
    const rect = svg.getBoundingClientRect();
    const vw = rect.width || window.innerWidth || 1600;
    const vh = rect.height || window.innerHeight || 1000;
    const a = vw / vh;
    let x, y, w, h;
    if (a >= 1) {
      h = 1000;
      w = Math.min(3000, 1000 * a);
      x = 800 - w / 2;
      y = 0;
    } else {
      w = 800;
      h = Math.min(2500, 800 / a);
      x = 440;
      y = 620 - 0.57 * h;
    }
    const vb = [x, y, w, h].map((n) => n.toFixed(2)).join('' '');
    svg.setAttribute(''viewBox'', vb);
    const v = $(''vignetteRect'');
    v.setAttribute(''x'', x.toFixed(2));
    v.setAttribute(''y'', y.toFixed(2));
    v.setAttribute(''width'', w.toFixed(2));
    v.setAttribute(''height'', h.toFixed(2));

    const extra = $(''flora-extra'');
    if (extra) {
      if (a < 1) {
        extra.removeAttribute(''display'');
        const s = a < 0.6 ? 1.5 : 1.14;
        const by = y + h + 8;
        $(''extra-left'').setAttribute(''transform'', ''translate('' + (x - 8).toFixed(1) + '' '' + by.toFixed(1) + '') scale('' + s + '')'');
        $(''extra-right'').setAttribute(''transform'', ''translate('' + (x + w + 8).toFixed(1) + '' '' + by.toFixed(1) + '') scale('' + (-s) + '' '' + s + '')'');
      } else {
        extra.setAttribute(''display'', ''none'');
      }
    }
  }

  let resizeRaf = 0;
  const scheduleFit = () => {
    cancelAnimationFrame(resizeRaf);
    resizeRaf = requestAnimationFrame(fitScene);
  };
  window.addEventListener(''resize'', scheduleFit);
  window.addEventListener(''orientationchange'', scheduleFit);
  if (''ResizeObserver'' in window) new ResizeObserver(scheduleFit).observe(svg);
  fitScene();

  /* ---- bicycle rig ---- */
  const BBX = 786, BBY = 698, CRANK_R = 42;
  const wheels = [
    { el: $(''wheel-rear''), cx: 618, cy: 688 },
    { el: $(''wheel-front''), cx: 972, cy: 688 }
  ];
  const crank = $(''crank'');
  const upper = $(''pelican-upper'');
  const legs = [
    { hipX: 748, hipY: 518, offset: 0, outline: $(''leg-right-outline''), fill: $(''leg-right-fill''), knee: $(''knee-right''), pedal: $(''pedal-right''), L1: 104, L2: 107 },
    { hipX: 730, hipY: 518, offset: Math.PI, outline: $(''leg-left-outline''), fill: $(''leg-left-fill''), knee: $(''knee-left''), pedal: $(''pedal-left''), L1: 104, L2: 107 }
  ];

  function solveLeg(leg, theta) {
    const ang = theta + leg.offset;
    const px = BBX + CRANK_R * Math.cos(ang);
    const py = BBY + CRANK_R * Math.sin(ang);
    const ax = px - 2, ay = py - 15;
    const dx = ax - leg.hipX, dy = ay - leg.hipY;
    const rawD = Math.hypot(dx, dy) || 1;
    const d = Math.min(rawD, leg.L1 + leg.L2 - 0.15);
    const ux = dx / rawD, uy = dy / rawD;
    const a = (leg.L1 * leg.L1 - leg.L2 * leg.L2 + d * d) / (2 * d);
    const h = Math.sqrt(Math.max(0, leg.L1 * leg.L1 - a * a));
    const kx = leg.hipX + ux * a + uy * h;
    const ky = leg.hipY + uy * a - ux * h;
    const tx = leg.hipX + ux * d;
    const ty = leg.hipY + uy * d;
    const dd = ''M '' + leg.hipX + '' '' + leg.hipY + '' L '' + kx.toFixed(2) + '' '' + ky.toFixed(2) + '' L '' + tx.toFixed(2) + '' '' + ty.toFixed(2);
    leg.outline.setAttribute(''d'', dd);
    leg.fill.setAttribute(''d'', dd);
    leg.knee.setAttribute(''cx'', kx.toFixed(2));
    leg.knee.setAttribute(''cy'', ky.toFixed(2));
    leg.pedal.setAttribute(''transform'', ''translate('' + px.toFixed(2) + '' '' + py.toFixed(2) + '')'');
  }

  const scrollers = [
    { el: $(''waveFarPattern''), width: 260, speed: 16 },
    { el: $(''waveMidPattern''), width: 420, speed: 36 },
    { el: $(''waveNearPattern''), width: 560, speed: 64 },
    { el: $(''plankPattern''), width: 420, speed: 370 }
  ];

  let wheelDeg = 0, crankRad = 0.55, scrollT = 0;
  let inView = true;
  const reduceQuery = window.matchMedia(''(prefers-reduced-motion: reduce)'');

  function applyMotionPreference() {
    if (reduceQuery.matches) svg.pauseAnimations();
    else svg.unpauseAnimations();
  }
  if (reduceQuery.addEventListener) reduceQuery.addEventListener(''change'', applyMotionPreference);
  else if (reduceQuery.addListener) reduceQuery.addListener(applyMotionPreference);
  applyMotionPreference();

  if (''IntersectionObserver'' in window) {
    new IntersectionObserver((entries) => {
      inView = entries[0].isIntersecting;
    }, { threshold: 0.01 }).observe(svg);
  }

  function render() {
    const wd = ((wheelDeg % 360) + 360) % 360;
    for (const w of wheels) {
      w.el.setAttribute(''transform'', ''rotate('' + wd.toFixed(2) + '' '' + w.cx + '' '' + w.cy + '')'');
    }
    const crankDeg = crankRad * 180 / Math.PI;
    crank.setAttribute(''transform'', ''rotate('' + crankDeg.toFixed(2) + '' '' + BBX + '' '' + BBY + '')'');
    solveLeg(legs[0], crankRad);
    solveLeg(legs[1], crankRad);
    const bob = Math.sin(crankRad * 2) * 1.5;
    const tilt = Math.sin(crankRad) * 0.55 + 0.4;
    upper.setAttribute(''transform'', ''translate(0 '' + bob.toFixed(2) + '') rotate('' + tilt.toFixed(2) + '' 770 520)'');
    for (const s of scrollers) {
      const off = (scrollT * s.speed) % s.width;
      s.el.setAttribute(''patternTransform'', ''translate('' + (-off).toFixed(2) + '' 0)'');
    }
  }

  let last = performance.now();
  function frame(now) {
    const dt = Math.min(0.05, Math.max(0, (now - last) / 1000));
    last = now;
    const active = inView && !document.hidden && !reduceQuery.matches;
    if (active) {
      wheelDeg += dt * 286;
      crankRad += dt * 130 * Math.PI / 180;
      if (crankRad > Math.PI * 2) crankRad -= Math.PI * 2;
      scrollT += dt;
      render();
    }
    requestAnimationFrame(frame);
  }
  render();
  requestAnimationFrame(frame);
})();
</script>
</body>
</html>
', '2026-12-16 00:00:00', '2026-12-16 00:00:00');
