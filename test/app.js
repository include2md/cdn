(function () {
  const logEl = document.getElementById('log');
  const baseInput = document.getElementById('base');
  const pathInput = document.getElementById('path');

  function log(msg) {
    const line = `[${new Date().toLocaleTimeString()}] ${msg}`;
    logEl.textContent += `${line}\n`;
    logEl.scrollTop = logEl.scrollHeight;
  }

  function targetUrl() {
    const base = baseInput.value.replace(/\/$/, '');
    const path = pathInput.value.startsWith('/') ? pathInput.value : `/${pathInput.value}`;
    return `${base}${path}`;
  }

  async function request(method, headers) {
    const res = await fetch(targetUrl(), { method, headers: headers || {} });
    const body = method === 'HEAD' ? '' : await res.text();
    const etag = res.headers.get('etag') || '-';
    const lm = res.headers.get('last-modified') || '-';
    const cc = res.headers.get('cache-control') || '-';
    const xs = res.headers.get('x-cache-status') || '-';
    log(`${method} ${res.status} | ETag=${etag} | Last-Modified=${lm} | Cache-Control=${cc} | X-Cache-Status=${xs}`);
    if (body) {
      log(`Body (first 120): ${body.slice(0, 120)}`);
    }
    return { res, body, etag, lm };
  }

  function testAssetLoad() {
    return new Promise((resolve) => {
      const url = targetUrl();

      const link = document.createElement('link');
      link.rel = 'stylesheet';
      link.href = url.replace(/\.js$/i, '.css').replace(/app\.[^.]+\.js$/i, 'style.4c8a10.css');
      link.onload = () => { document.getElementById('style-status').textContent = 'loaded'; log(`CSS loaded: ${link.href}`); };
      link.onerror = () => { document.getElementById('style-status').textContent = 'failed'; log(`CSS failed: ${link.href}`); };
      document.head.appendChild(link);

      const script = document.createElement('script');
      script.src = url;
      script.onload = () => { document.getElementById('script-status').textContent = 'loaded'; log(`JS loaded: ${script.src}`); };
      script.onerror = () => { document.getElementById('script-status').textContent = 'failed'; log(`JS failed: ${script.src}`); };
      document.body.appendChild(script);

      const img = document.getElementById('asset-img');
      const imgUrl = (baseInput.value.replace(/\/$/, '')) + '/assets/logo.a91d22.svg';
      img.onload = () => { document.getElementById('image-status').textContent = 'loaded'; log(`IMG loaded: ${imgUrl}`); resolve(); };
      img.onerror = () => { document.getElementById('image-status').textContent = 'failed'; log(`IMG failed: ${imgUrl}`); resolve(); };
      img.src = imgUrl;
    });
  }

  async function runFull() {
    log('=== Start full test ===');
    await testAssetLoad();
    const r1 = await request('GET');
    await request('GET');

    if (r1.etag && r1.etag !== '-') {
      await request('GET', { 'If-None-Match': r1.etag });
    } else {
      log('Skip If-None-Match: missing ETag');
    }

    if (r1.lm && r1.lm !== '-') {
      await request('GET', { 'If-Modified-Since': r1.lm });
    } else {
      log('Skip If-Modified-Since: missing Last-Modified');
    }

    await request('HEAD');
    log('=== Done ===');
  }

  document.getElementById('btn-load').addEventListener('click', () => { testAssetLoad(); });
  document.getElementById('btn-get').addEventListener('click', () => { request('GET'); });
  document.getElementById('btn-head').addEventListener('click', () => { request('HEAD'); });
  document.getElementById('btn-etag').addEventListener('click', async () => {
    const first = await request('GET');
    if (first.etag && first.etag !== '-') await request('GET', { 'If-None-Match': first.etag });
  });
  document.getElementById('btn-ims').addEventListener('click', async () => {
    const first = await request('GET');
    if (first.lm && first.lm !== '-') await request('GET', { 'If-Modified-Since': first.lm });
  });
  document.getElementById('btn-seq').addEventListener('click', runFull);
})();
