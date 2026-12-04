import { createHmac, timingSafeEqual } from 'node:crypto';

const eq = (a, b) => {
  const x = Buffer.from(a), y = Buffer.from(b);
  return x.length === y.length && timingSafeEqual(x, y);
};

export const adminLogin = () => [process.env.JWTB_ADMIN_USER || '', process.env.JWTB_ADMIN_PASSWORD || ''];
export const removeToken = (password, id) => createHmac('sha256', password).update(`remove ${id}`).digest('hex');
export const tokenOK = (password, id, t) => eq(t || '', removeToken(password, id));

// null when the request is signed in; otherwise the response to send (404 when the page is off, 401 to ask for a login).
export function adminGate(request) {
  const [user, pass] = adminLogin();
  if (!user || !pass) return new Response('Not found', { status: 404 });
  const m = /^Basic (.+)$/.exec(request.headers.get('authorization') || '');
  const [u = '', ...p] = m ? Buffer.from(m[1], 'base64').toString().split(':') : [];
  if (m && eq(u, user) && eq(p.join(':'), pass)) return null;
  return new Response('sign in', { status: 401, headers: { 'WWW-Authenticate': 'Basic realm="Jam with the Band songs", charset="UTF-8"' } });
}
