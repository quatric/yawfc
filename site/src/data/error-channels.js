// What the channel reverse-engineering notes say about the error codes the channels print.
// Every entry comes from the "error codes" section of one write-up; `kind` says how sure it is:
//   documented  read straight from the channel's code
//   inferred    the code is real but its meaning is a best reading of the surrounding code
//   absent      the notes checked the binary and this code is never produced

const gist = (id) => `https://gist.github.com/quatric/${id}`;

export const channels = {
  vote: { name: 'Everybody Votes Channel', build: 'USA v512', url: gist('0b852dbe7f4921eed685cdd2ec3bf021'), section: 'section 11' },
  cmoc: { name: 'Check Mii Out Channel', build: 'USA v512', url: gist('a54c689066e97770488a880e5e355329'), section: 'section 5' },
  news: { name: 'Wii News Channel', build: 'USA v7', url: gist('e571ed2400339867bf9d52701e59db24'), section: 'section 4', prefix: 'NEWS' },
  forecast: { name: 'Wii Forecast Channel', build: 'USA v7', url: gist('23267cf80416303da28ef186551a88df'), section: 'section 6', prefix: 'FORE' },
  nintendo: { name: 'Nintendo Channel', build: null, url: gist('d8bb5b80c1a7fb0db9f845a4926aaa75'), section: 'section 8' },
};

const done = (ch, title, text, kind = 'documented') => ({ ch, title, text, kind });
const WC24 = ['news', 'forecast'];
const TRANSPORT = ['vote', 'cmoc'];

// News and Forecast share one source tree: six codes, shown as NEWS###### / FORE######
const newsForecast = {
  1: 'NANDDelete() failed while the channel was recreating its WiiConnect24 virtual file, and the NAND result was not "corrupt".',
  2: 'The catch-all of the channel\'s WiiConnect24 error mapper: a WiiConnect24 error that no other rule recognised.',
  3: 'A WiiConnect24 virtual-file read, open, close or unmount failed.',
  5: 'The download task could not be read back: NWC24GetDlTask() returned -13, the stored task URL did not match the expected one, or mounting the virtual file failed.',
  6: 'The error screen was reached with no server message and no identifiable cause. In practice this often means "Invalid data", or that your Wii\'s date and time are incorrect.',
  99: 'The downloaded data was truncated or corrupt: LZ decompression never finished.',
};

// Check Mii Out's hardcoded 252xxx codes, in the order its response checks run
const cmocChain = {
  252101: 'the first check',
  252201: 'the second check',
  252301: 'the tag/header parse',
  252302: 'the tag mismatch check',
  252102: 'a check after the tag mismatch check',
  252103: 'a check after the tag mismatch check',
  252104: 'the last check',
};

// Nintendo Channel: every code is a literal, with the channel's internal reason beside it
const nintendoCodes = {
  260100: -109, 260500: -109, 262000: -209, 262102: -207, 262103: -206,
  262301: -209, 262303: -209, 262501: -210, 267104: -107, 268404: -108, 269388: -109,
};
const nintendoAbsent = new Set([262001, 262002, 262004, 262005, 262006, 262007, 262100, 262101, 262104,
  262200, 262201, 262202, 262203, 262204, 262205]);

// Connection codes (the 5xxxx family): |base| + interface index
const interfaces = {
  20: 'Wii network settings 1 (wired)', 21: 'Wii network settings 2 (wired)', 22: 'Wii network settings 3 (wired)',
  30: 'Wii network settings 1 (wireless)', 31: 'Wii network settings 2 (wireless)', 32: 'Wii network settings 3 (wireless)',
  40: 'Wii network settings 1 (Wi-Fi USB Connector)', 41: 'Wii network settings 2 (Wi-Fi USB Connector)', 42: 'Wii network settings 3 (Wi-Fi USB Connector)',
};
const soStartup = {
  50300: 'SOStartup error -28',
  50200: 'SOStartup error -45',
  50400: 'SOStartup error -62',
  51300: 'SOStartup error -39, -48, -76 or -120 to -114',
  51400: 'SOStartup error -39, -48, -76 or -120 to -114 (or -121) on a wired interface',
  51000: 'SOStartup error -121',
  52000: 'SOStartup error -102 to -100',
  52700: 'SOStartup error -111',
  50100: 'any other SOStartup error (the channel logs "Unknown SOStartup Error")',
};

// WiiConnect24 codes (the 109xxx family): the IOS error number the channel hit, as 109000 or 109100 plus its negative
const ios109000 = [1, 14, 16, 17, 18, 19, 20, 21, 22, 26, 29, 38, 42, 43, 46, 49];
const ios109100 = [1, 11, 42];
const wc24Fixed = {
  109106: 'The WiiConnect24 subsystem returned -6.',
  109107: 'WiiConnect24 is disabled, or the permission or flag bits are missing.',
  109112: 'IOS reports WiiConnect24 state 2.',
  109133: 'The WiiConnect24 config blob could not be read.',
  109139: 'The WiiConnect24 bit is clear in the console\'s config.',
  109144: 'The console\'s WiiConnect24 config is in the wrong mode.',
};

const nhttp = (e) => `NHTTP error ${e}`;

/** All channel results for a code. `only` limits them to one channel's id (for a NEWS or FORE prefix). */
export function channelResults(n, only = null) {
  const out = [];
  const add = (r) => { if (!only || r.ch.includes(only)) out.push(r); };

  if (newsForecast[n]) {
    add(done(WC24, `Shown as NEWS${String(n).padStart(6, '0')} or FORE${String(n).padStart(6, '0')}`, `${newsForecast[n]} The text under the code reads "Unable to download the latest information."`));
  } else if (n === 4 || n === 7) {
    add(done(WC24, `NEWS${String(n).padStart(6, '0')} and FORE${String(n).padStart(6, '0')} are never shown`,
      'The channel\'s status slots that would produce this number all show a message instead, so it was never allocated.', 'absent'));
  }

  // transport codes, shared by Everybody Votes and Check Mii Out
  if (n === 230513) add(done(TRANSPORT, 'NHTTP error -1', 'The HTTP task handle was no longer in the channel\'s task list.'));
  if (n >= 230100 && n <= 232000 && n % 100 === 0) {
    const e = (n - 230000) / 100;
    add(done(TRANSPORT, nhttp(e), e === 10
      ? 'The common transport failure: raised before any HTTP status exists, so you see this instead of a status-based code.'
      : e === 14 ? 'NHTTP error 14 is the SSL/certificate class; a code above 231400 adds the SSL detail on top.'
        : 'The code is 230000 plus 100 for every NHTTP error number.'));
  }
  if (n > 231400 && n < 232000 && n % 100 !== 0) {
    add(done(TRANSPORT, `SSL or certificate failure, detail ${n - 231400}`, 'NHTTP error 14 with the SSL detail code added to 231400.'));
  }
  if (n >= 237588 && n <= 238087 && n - 237488 !== 200) {
    const s = n - 237488;
    add(done(TRANSPORT, `HTTP status ${s}`, `The server answered ${s} instead of 200. The code is 237488 plus the status.${s === 404 ? ' 404 is what a server missing the file looks like.' : ''}`));
  }
  if (n === 239999) add(done(TRANSPORT, 'Request aborted', 'The channel gave up on the request itself.'));
  if (n === 239000) add(done(TRANSPORT, 'Task never started', 'The download task was still in state 0.'));
  if (n === 239001) add(done(TRANSPORT, 'Unexpected task state', 'The download task was in state 7 or higher.'));
  if (n === 239002) add(done(TRANSPORT, 'Generic fallback', 'No specific code was available for the failed task.'));

  // Check Mii Out's own header and status codes
  if (n >= 257100 && n <= 257999) add(done(['cmoc'], `X-RESULT ${n - 257000}`, 'The server\'s X-RESULT header was 100 or higher. The code is 257000 plus the header value; below 100 is not an error.'));
  if (n >= 258300 && n <= 258999) add(done(['cmoc'], `HTTP status ${n - 258000}`, `The server answered ${n - 258000}. The code is 258000 plus the status, for statuses of 300 and up.`));
  if (cmocChain[n]) {
    add(done(['cmoc'], `Response check: ${cmocChain[n]}`,
      'One of seven codes hardcoded in the channel\'s response validation. The channel has six checks: connection dropped, DNS or SSL failure, malformed CES, tag mismatch, region mismatch, and language or target mismatch. Which code belongs to which is a best reading, not something a string confirms.', 'inferred'));
  }

  // connection codes
  if (n === 50299) {
    add(done(TRANSPORT, 'No network configuration', 'None of the console\'s three connection settings is enabled.'));
  } else if (n >= 50100 && n < 53000) {
    for (const [base, what] of Object.entries(soStartup)) {
      const idx = n - Number(base);
      if (interfaces[idx]) {
        add(done(TRANSPORT, `Connection failed on ${interfaces[idx]}`, `The channel's network start-up failed with ${what}. The code is ${base} plus the interface number ${idx}.`));
      }
    }
  }

  // WiiConnect24 codes
  if (n > 109000 && n < 109100 && ios109000.includes(n - 109000)) {
    add(done(TRANSPORT, `WiiConnect24 error, IOS error -${n - 109000}`, 'Hit while opening or starting up WiiConnect24. The code is 109000 plus the IOS error number.'));
  }
  if (n > 109100 && n < 109200 && ios109100.includes(n - 109100)) {
    add(done(TRANSPORT, `WiiConnect24 error, IOS error -${n - 109100}`, 'Hit while scanning the WiiConnect24 task list. The code is 109100 plus the IOS error number. This path can also show a code copied from the console\'s own WiiConnect24 error history.'));
  }
  if (wc24Fixed[n]) add(done(TRANSPORT, 'WiiConnect24 error', wc24Fixed[n]));

  // Nintendo Channel
  if (nintendoCodes[n] !== undefined) {
    add(done(['nintendo'], `Hardcoded, internal reason ${nintendoCodes[n]}`, n === 262000
      ? 'The Mobiclip video status check failed (MO_STATUS_ERROR). The notes have not mapped the other codes to a cause.'
      : 'One of the eleven codes hardcoded in the channel. The notes have not mapped it to a cause yet.'));
  } else if (nintendoAbsent.has(n)) {
    add(done(['nintendo'], 'Not in the Nintendo Channel', 'The channel\'s code builds no such number. Tables that list it as a separate error were not read from the binary.', 'absent'));
  }

  return out;
}

/**
 * Splits what someone typed into a number and an optional channel prefix: "237892", "NEWS000006", "FORE 000003".
 * Returns null when it is not a code.
 */
export function parseCode(text) {
  const m = /^\s*(NEWS|FORE)?[\s_-]*(\d[\d\s-]*)\s*$/i.exec(text);
  if (!m) return null;
  const digits = m[2].replace(/\D/g, '');
  if (!digits || digits.length > 7) return null;
  const prefix = m[1] ? m[1].toUpperCase() : null;
  return { n: Number(digits), digits, prefix, only: prefix === 'NEWS' ? 'news' : prefix === 'FORE' ? 'forecast' : null };
}
