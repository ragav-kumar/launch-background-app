import { useEffect, useRef, useState } from 'react';

// background_app.exe serves Server-Sent Events here for a few seconds after it is launched.
const EVENTS_URL = 'http://127.0.0.1:17321/events';
// How long to keep trying to reach background_app.exe after clicking Launch
// (covers the browser's "Open background_app?" confirmation dialog).
const CONNECT_TIMEOUT_MS = 30_000;
const RETRY_MS = 500;

export default function App() {
  const [text, setText] = useState('Click "Launch" to start background_app.exe.');
  const cleanupRef = useRef(null);

  useEffect(() => () => cleanupRef.current?.(), []);

  function launch() {
    cleanupRef.current?.();

    const number = Math.floor(Math.random() * 1_000_000);
    const lines = [`Launching launch-poc://${number} ...`];
    const show = (line) => {
      if (line) lines.push(line);
      setText(lines.join('\n'));
    };
    show();

    // Hand the URL to Windows, which starts the associated background_app.exe.
    window.location.href = `launch-poc://${number}`;

    const deadline = Date.now() + CONNECT_TIMEOUT_MS;
    let source = null;
    let timer = null;
    let stopped = false;

    const stop = () => {
      stopped = true;
      clearTimeout(timer);
      source?.close();
    };
    cleanupRef.current = stop;

    const connect = () => {
      if (stopped) return;
      let opened = false;
      source = new EventSource(EVENTS_URL);
      source.onopen = () => {
        opened = true;
        show('Connected to background_app.exe');
      };
      source.onmessage = (e) => show(e.data);
      source.addEventListener('done', (e) => {
        show(e.data === 'busy' ? 'background_app.exe is busy with another client.' : 'background_app.exe finished.');
        stop();
      });
      source.onerror = () => {
        source.close();
        if (stopped) return;
        if (opened) {
          show('Connection to background_app.exe lost.');
          stop();
        } else if (Date.now() < deadline) {
          timer = setTimeout(connect, RETRY_MS); // app not started yet; keep trying
        } else {
          show('Gave up: background_app.exe did not respond. Is launch-poc:// registered?');
          stop();
        }
      };
    };
    connect();
  }

  return (
    <main style={{ fontFamily: 'sans-serif', padding: '2rem' }}>
      <button onClick={launch}>Launch</button>
      <p style={{ whiteSpace: 'pre-line' }}>{text}</p>
    </main>
  );
}
