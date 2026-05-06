
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>ASCII Art Generator</title>
<link href="https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@400;500&family=Syne:wght@400;500;700&display=swap" rel="stylesheet">
<style>
  *, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }

  :root {
    --green: #1D9E75;
    --green-light: #E1F5EE;
    --green-mid: #0F6E56;
    --green-dark: #085041;
    --bg: #0d1117;
    --bg2: #161b22;
    --bg3: #21262d;
    --border: #30363d;
    --text: #e6edf3;
    --text-muted: #8b949e;
    --mono: 'JetBrains Mono', monospace;
    --sans: 'Syne', sans-serif;
  }

  body {
    background: var(--bg);
    color: var(--text);
    font-family: var(--sans);
    min-height: 100vh;
    padding: 3rem 1.5rem;
  }

  .container {
    max-width: 780px;
    margin: 0 auto;
  }

  /* Hero */
  .hero {
    border: 1px solid var(--border);
    border-radius: 12px;
    padding: 2.5rem;
    margin-bottom: 2rem;
    position: relative;
    overflow: hidden;
    background: var(--bg2);
  }

  .hero-ascii {
    font-family: var(--mono);
    font-size: 8px;
    line-height: 1.3;
    color: var(--green);
    opacity: 0.12;
    position: absolute;
    top: 0; right: 0;
    padding: 1rem;
    pointer-events: none;
    white-space: pre;
    user-select: none;
  }

  .badge {
    display: inline-block;
    background: var(--green-dark);
    color: var(--green-light);
    font-family: var(--mono);
    font-size: 11px;
    padding: 3px 12px;
    border-radius: 20px;
    margin-bottom: 1.25rem;
    letter-spacing: 0.5px;
  }

  .hero h1 {
    font-size: 28px;
    font-weight: 700;
    letter-spacing: -0.5px;
    margin-bottom: 0.75rem;
    line-height: 1.2;
  }

  .hero h1 span { color: var(--green); }

  .hero p {
    font-size: 15px;
    color: var(--text-muted);
    line-height: 1.8;
    max-width: 560px;
  }

  /* Sections */
  .section { margin-bottom: 2rem; }

  .section-label {
    font-family: var(--mono);
    font-size: 11px;
    color: var(--green);
    text-transform: uppercase;
    letter-spacing: 2px;
    margin-bottom: 1rem;
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .section-label::after {
    content: '';
    flex: 1;
    height: 1px;
    background: var(--border);
  }

  .prose {
    font-size: 15px;
    line-height: 1.8;
    color: var(--text-muted);
  }

  .prose strong { color: var(--text); font-weight: 500; }

  /* Command block */
  .cmd-block {
    background: var(--bg);
    border: 1px solid var(--border);
    border-left: 3px solid var(--green);
    border-radius: 8px;
    padding: 1rem 1.25rem;
    font-family: var(--mono);
    font-size: 14px;
    color: var(--green);
    margin: 1rem 0;
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .cmd-block::before {
    content: '$';
    color: var(--green-mid);
    font-weight: 500;
    opacity: 0.7;
  }

  /* Flags */
  .flags {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
    gap: 10px;
    margin-top: 0.75rem;
  }

  .flag-card {
    background: var(--bg2);
    border: 1px solid var(--border);
    border-radius: 8px;
    padding: 1rem 1.25rem;
    transition: border-color 0.2s;
  }

  .flag-card:hover { border-color: var(--green-mid); }

  .flag-name {
    font-family: var(--mono);
    font-size: 16px;
    color: var(--green);
    font-weight: 500;
    margin-bottom: 4px;
  }

  .flag-style {
    font-size: 12px;
    color: var(--text-muted);
  }

  .flag-default {
    display: inline-block;
    font-size: 10px;
    background: var(--green-dark);
    color: var(--green-light);
    padding: 1px 7px;
    border-radius: 10px;
    margin-left: 6px;
    vertical-align: middle;
  }

  /* Escapes */
  .escapes {
    display: flex;
    flex-direction: column;
    gap: 8px;
    margin-top: 0.75rem;
  }

  .escape-row {
    display: flex;
    align-items: center;
    gap: 14px;
    font-size: 14px;
    padding: 8px 0;
    border-bottom: 1px solid var(--border);
  }

  .escape-row:last-child { border-bottom: none; }

  .escape-code {
    font-family: var(--mono);
    color: var(--green);
    background: var(--bg);
    border: 1px solid var(--border);
    border-radius: 4px;
    padding: 2px 10px;
    min-width: 52px;
    text-align: center;
    font-size: 13px;
    flex-shrink: 0;
  }

  .escape-meaning { color: var(--text-muted); }

  /* Architecture */
  .arch-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
    gap: 10px;
    margin-top: 0.75rem;
  }

  .arch-card {
    background: var(--bg2);
    border: 1px solid var(--border);
    border-radius: 8px;
    padding: 0.875rem 1rem;
    transition: border-color 0.2s;
  }

  .arch-card:hover { border-color: var(--green-mid); }

  .arch-file {
    font-family: var(--mono);
    font-size: 12px;
    color: var(--green);
    margin-bottom: 4px;
    word-break: break-all;
  }

  .arch-role {
    font-size: 12px;
    color: var(--text-muted);
  }

  /* Credits */
  .credits {
    border: 1px solid var(--border);
    border-radius: 12px;
    padding: 1.5rem;
    background: var(--bg2);
    margin-top: 2rem;
  }

  .credit-members {
    display: flex;
    gap: 12px;
    flex-wrap: wrap;
    margin-top: 0.75rem;
  }

  .member {
    display: flex;
    align-items: center;
    gap: 10px;
    background: var(--bg3);
    border: 1px solid var(--border);
    border-radius: 8px;
    padding: 8px 14px;
  }

  .avatar {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    background: var(--green-dark);
    color: var(--green-light);
    font-family: var(--mono);
    font-size: 11px;
    font-weight: 500;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }

  .member-name {
    font-size: 14px;
    font-weight: 500;
    color: var(--text);
  }

  .member-handle {
    font-family: var(--mono);
    font-size: 11px;
    color: var(--text-muted);
  }

  /* Footer */
  .footer {
    margin-top: 3rem;
    text-align: center;
    font-family: var(--mono);
    font-size: 11px;
    color: var(--border);
  }
</style>
</head>
<body>
<div class="container">

  <div class="hero">
    <pre class="hero-ascii"> _   _      _ _
| | | | ___| | | ___
| |_| |/ _ \ | |/ _ \
|  _  |  __/ | | (_) |
|_| |_|\___|_|_|\___/
  __ _ _ __ | |_
 / _` | '__|| __|
| (_| | |   | |_
 \__,_|_|    \__|</pre>
    <div class="badge">go · ascii-art · zone01kisumu</div>
    <h1>ASCII <span>Art</span> Generator</h1>
    <p>A Go application that transforms terminal input into stylized ASCII art, rendered directly in the terminal using pre-configured banner templates.</p>
  </div>

  <div class="section">
    <div class="section-label">Description</div>
    <p class="prose">
      Developed exclusively in Go using <strong>standard packages</strong>, the project consists of a <strong>main.go</strong> entry point and an <strong>ascii/</strong> directory housing three banner files — <strong>shadow.txt</strong>, <strong>standard.txt</strong>, and <strong>thinkertoy.txt</strong>. These templates follow the ASCII table order and provide distinct visual styles for every printable character. The folder also contains <strong>asciiart.go</strong> and <strong>filereader.go</strong>, which manage banner reading and output rendering.
    </p>
  </div>

  <div class="section">
    <div class="section-label">Architecture</div>
    <div class="arch-grid">
      <div class="arch-card"><div class="arch-file">main.go</div><div class="arch-role">Entry point</div></div>
      <div class="arch-card"><div class="arch-file">ascii/asciiart.go</div><div class="arch-role">Rendering logic</div></div>
      <div class="arch-card"><div class="arch-file">ascii/filereader.go</div><div class="arch-role">Banner file reader</div></div>
      <div class="arch-card"><div class="arch-file">ascii/standard.txt</div><div class="arch-role">Standard banner</div></div>
      <div class="arch-card"><div class="arch-file">ascii/shadow.txt</div><div class="arch-role">Shadow banner</div></div>
      <div class="arch-card"><div class="arch-file">ascii/thinkertoy.txt</div><div class="arch-role">Thinkertoy banner</div></div>
    </div>
  </div>

  <div class="section">
    <div class="section-label">Usage</div>
    <div class="cmd-block">go run . [flag] [input]</div>
    <p class="prose">You may use <strong>main.go</strong> instead of the dot. Wrap input in double quotes or provide as raw text — raw text requires escaping all bash special characters.</p>
  </div>

  <div class="section">
    <div class="section-label">Flags</div>
    <div class="flags">
      <div class="flag-card">
        <div class="flag-name">(none) <span class="flag-default">default</span></div>
        <div class="flag-style">Standard style</div>
      </div>
      <div class="flag-card">
        <div class="flag-name">-s</div>
        <div class="flag-style">Shadow style</div>
      </div>
      <div class="flag-card">
        <div class="flag-name">-t</div>
        <div class="flag-style">Thinkertoy style</div>
      </div>
    </div>
  </div>

  <div class="section">
    <div class="section-label">Escape sequences</div>
    <div class="escapes">
      <div class="escape-row"><span class="escape-code">\n</span><span class="escape-meaning">New line — display text on separate lines</span></div>
      <div class="escape-row"><span class="escape-code">\t</span><span class="escape-meaning">Horizontal tab</span></div>
      <div class="escape-row"><span class="escape-code">\v</span><span class="escape-meaning">Vertical tab</span></div>
      <div class="escape-row"><span class="escape-code">\f</span><span class="escape-meaning">Form feed</span></div>
      <div class="escape-row"><span class="escape-code">\r</span><span class="escape-meaning">Carriage return</span></div>
      <div class="escape-row"><span class="escape-code">\b</span><span class="escape-meaning">Backspace</span></div>
      <div class="escape-row"><span class="escape-code">DEL</span><span class="escape-meaning">Delete character</span></div>
    </div>
  </div>

  <div class="credits">
    <div class="section-label" style="margin-bottom:0.75rem">Credits</div>
    <div class="credit-members">
      <div class="member">
        <div class="avatar">MM</div>
        <div>
          <div class="member-name">Moses Milimu</div>
          <div class="member-handle">#mamani</div>
        </div>
      </div>
      <div class="member">
        <div class="avatar">NJ</div>
        <div>
          <div class="member-name">Nicole Judith</div>
          <div class="member-handle">#njudith</div>
        </div>
      </div>
      <div class="member">
        <div class="avatar">JO</div>
        <div>
          <div class="member-name">Jack Ogonda</div>
          <div class="member-handle">#jacomondi</div>
        </div>
      </div>
    </div>
  </div>

  <div class="footer">ascii-art · zone01kisumu · go</div>

</div>
</body>
</html>