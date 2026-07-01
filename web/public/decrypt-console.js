/**
 * SecureLink 消息解密 — 浏览器 Console 脚本
 *
 * 使用方法：
 *   1. 在 SecureLink 页面上按 F12 打开 Console
 *   2. 修改下面 PEER_ID 为对方的用户 ID
 *   3. 粘贴整段代码到 Console，回车执行
 *
 * 结果会打印在 Console 中，同时存到 window.__decrypted 方便复制。
 */

// ========== 改这里 ==========
const PEER_ID = '6ad04e2c-52a5-46f5-916a-51bda67bdea8';
// =============================

(async () => {
  // 1. 加载你的 ECDH 私钥
  const encPrivJwk = JSON.parse(localStorage.getItem('enc_private_key'));
  if (!encPrivJwk) return console.error('❌ 没找到 enc_private_key，请先登录');
  const myPriv = await crypto.subtle.importKey(
    'jwk', encPrivJwk,
    { name: 'ECDH', namedCurve: 'P-256' },
    true,
    ['deriveKey', 'deriveBits']
  );
  console.log('✅ 私钥已加载');

  // 2. 从 Vue Pinia store 拿到对方公钥
  const appEl = document.querySelector('#app');
  const vueApp = appEl?.__vue_app__;
  if (!vueApp) return console.error('❌ 找不到 Vue app 实例');

  const pinia = vueApp.config.globalProperties.$pinia;
  if (!pinia) return console.error('❌ 找不到 Pinia');

  const chatState = pinia.state.value?.chat;
  const friends = chatState?.friends || [];
  const friend = friends.find(f => f.id === PEER_ID);
  if (!friend?.public_key) return console.error('❌ 找不到对方公钥，请确认好友列表已加载，当前好友:', friends.map(f => f.id));
  console.log('✅ 对方公钥已获取:', friend.username);

  const peerPub = await crypto.subtle.importKey(
    'jwk', JSON.parse(friend.public_key),
    { name: 'ECDH', namedCurve: 'P-256' },
    true,
    []
  );

  // 3. ECDH → AES-256-GCM 会话密钥
  const sessionKey = await crypto.subtle.deriveKey(
    { name: 'ECDH', public: peerPub },
    myPriv,
    { name: 'AES-GCM', length: 256 },
    false,
    ['encrypt', 'decrypt']
  );
  console.log('✅ 会话密钥已派生');

  // 4. 读取所有消息并解密
  const chatKey = 'chat_messages_user:' + PEER_ID;
  const raw = localStorage.getItem(chatKey);
  if (!raw) return console.error('❌ 没有找到聊天记录, key:', chatKey);

  const messages = JSON.parse(raw);
  console.log(`📨 共 ${messages.length} 条消息`);

  const myId = JSON.parse(localStorage.getItem('user') || '{}').id;
  const results = [];

  for (const msg of messages) {
    const p = msg.payload;
    if (!p?.ciphertext || !p?.iv) {
      results.push({ ...msg, plaintext: '(非加密消息)' });
      continue;
    }
    try {
      const ct = Uint8Array.from(atob(p.ciphertext), c => c.charCodeAt(0));
      const iv = Uint8Array.from(atob(p.iv), c => c.charCodeAt(0));
      const decrypted = await crypto.subtle.decrypt(
        { name: 'AES-GCM', iv, tagLength: 128 },
        sessionKey,
        ct
      );
      const text = new TextDecoder().decode(decrypted);
      results.push({
        sender: msg.sender_id === myId ? '我' : (friend.username || PEER_ID),
        time: new Date(msg.timestamp).toLocaleString('zh-CN'),
        plaintext: text,
        hasSignature: !!p.signature,
      });
    } catch (e) {
      results.push({ error: e.message, sender: msg.sender_id, timestamp: msg.timestamp });
    }
  }

  // 5. 输出
  console.log('========== 解密结果 ==========');
  console.table(results);
  for (const r of results) {
    if (r.plaintext) console.log(`[${r.time}] ${r.sender}: ${r.plaintext}`);
    else if (r.error) console.log(`❌ 解密失败: ${r.error}`);
  }
  console.log('==============================');

  window.__decrypted = results;
  console.log('💡 结果已存到 window.__decrypted');
  console.log('   copy(JSON.stringify(window.__decrypted, null, 2)) 可复制全部');
})();
