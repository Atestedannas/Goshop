/**
 * goshop 前端加解密工具
 * 使用 Web Crypto API，无需额外依赖
 */

const PUBLIC_KEY_BASE64 = 'MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAsuyd5/T9Bl6l/OozZZgKhrxak3fV+jgpyV7lxFpx7C/oZyvoexsO7ECdLvk0B4xnoek/mi2dBn9GKva/1oJCxhfAKSxuT/Cu8kbpOxtZvcfjZiTjCR4FHvqCzZzKRt2JBgQbijNhymSYKflDpcYTVVR6lZzDiYTewKK9wuZPPqORSLqUDD/tAUzk4wkPylYi/vCfupdBNl1Qa44fbYeYSnyoS21jwXi+slZB+0PGdlTYgSFFCfkxNLWX2PaiyoEUnD+PFxfWPhoGErQoeova/kGSCzoD5Bz3KTb0bwcyfRsY4EeR+THXljOm1FAqc9Blvgn19oS6Tt2VyfylKjnIfwIDAQAB';

/**
 * PEM 头尾 → Base64 → ArrayBuffer
 */
async function importRsaPublicKey() {
  const binary = atob(PUBLIC_KEY_BASE64);
  const bytes = new Uint8Array(binary.length);
  for (let i = 0; i < binary.length; i++) bytes[i] = binary.charCodeAt(i);
  return crypto.subtle.importKey(
    'spki',
    bytes.buffer,
    { name: 'RSA-OAEP', hash: 'SHA-256' },
    false,
    ['encrypt']
  );
}

/**
 * 生成随机 AES-256 密钥
 */
function generateAesKey() {
  return crypto.subtle.generateKey({ name: 'AES-GCM', length: 256 }, true, ['encrypt', 'decrypt']);
}

/**
 * AES-GCM 加密 → Base64 字符串
 */
async function aesEncrypt(key, plaintext) {
  const encoder = new TextEncoder();
  const data = encoder.encode(plaintext);
  const iv = crypto.getRandomValues(new Uint8Array(12)); // GCM nonce 12 bytes
  const encrypted = await crypto.subtle.encrypt({ name: 'AES-GCM', iv }, key, data);
  const combined = new Uint8Array(iv.length + encrypted.byteLength);
  combined.set(iv);
  combined.set(new Uint8Array(encrypted), iv.length);
  return btoa(String.fromCharCode(...combined));
}

/**
 * Base64 字符串 → AES-GCM 解密
 */
async function aesDecrypt(key, base64Cipher) {
  const raw = Uint8Array.from(atob(base64Cipher), c => c.charCodeAt(0));
  const iv = raw.slice(0, 12);
  const ciphertext = raw.slice(12);
  const decrypted = await crypto.subtle.decrypt({ name: 'AES-GCM', iv }, key, ciphertext);
  return new TextDecoder().decode(decrypted);
}

/**
 * 加密后的 fetch 封装，用法同 fetch
 */
async function cryptoFetch(url, options = {}) {
  const aesKey = await generateAesKey();
  const rsaPubKey = await importRsaPublicKey();

  // 导出 AES key → RSA 公钥加密 → Base64 → 放入请求头
  const rawAes = await crypto.subtle.exportKey('raw', aesKey);
  const encryptedAes = await crypto.subtle.encrypt({ name: 'RSA-OAEP' }, rsaPubKey, rawAes);
  const xAesKey = btoa(String.fromCharCode(...new Uint8Array(encryptedAes)));

  // AES 加密请求体
  let body = null;
  if (options.body) {
    body = await aesEncrypt(aesKey, options.body);
  }

  const resp = await fetch(url, {
    ...options,
    headers: {
      ...options.headers,
      'X-Aes-Key': xAesKey,
      'Content-Type': 'text/plain', // 密文不是 JSON
    },
    body,
  });

  // AES 解密响应体
  const respText = await resp.text();
  if (!respText) return null;

  const decrypted = await aesDecrypt(aesKey, respText);
  return JSON.parse(decrypted);
}

// ===== 使用示例 =====
// cryptoFetch('/api/user/login', {
//   method: 'POST',
//   body: JSON.stringify({ passport: 'admin', password: '123456' }),
// }).then(data => console.log(data));
