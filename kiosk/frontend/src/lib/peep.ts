// Scanner sounds, synthesised with Web Audio so there is no file to ship.
// A short high "peep" when a scan adds an item, the sound people know from
// supermarket tills; a lower double tone when the scan added nothing.

let ctx: AudioContext | null = null;

function audio(): AudioContext | null {
  if (typeof window === "undefined" || !("AudioContext" in window)) return null;
  if (!ctx) {
    ctx = new AudioContext();
    // Some webviews start audio suspended until the first touch; wake it then.
    const wake = () => void ctx?.resume();
    window.addEventListener("pointerdown", wake, { once: true });
  }
  if (ctx.state === "suspended") void ctx.resume();
  return ctx;
}

function tone(ac: AudioContext, freq: number, start: number, length: number) {
  const osc = ac.createOscillator();
  const gain = ac.createGain();
  osc.type = "square";
  osc.frequency.value = freq;
  // Quick fade in and out so the tone doesn't click.
  gain.gain.setValueAtTime(0, start);
  gain.gain.linearRampToValueAtTime(0.12, start + 0.005);
  gain.gain.setValueAtTime(0.12, start + length - 0.015);
  gain.gain.linearRampToValueAtTime(0, start + length);
  osc.connect(gain).connect(ac.destination);
  osc.start(start);
  osc.stop(start + length);
}

/** A scan added an item. */
export function peep() {
  const ac = audio();
  if (ac) tone(ac, 2700, ac.currentTime, 0.09);
}

/** A scan added nothing (unknown or unavailable barcode). */
export function buzz() {
  const ac = audio();
  if (!ac) return;
  tone(ac, 440, ac.currentTime, 0.12);
  tone(ac, 330, ac.currentTime + 0.16, 0.18);
}
