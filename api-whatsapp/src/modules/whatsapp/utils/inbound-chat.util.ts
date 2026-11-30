import type { WAMessage } from '@whiskeysockets/baileys';
import { isPersonalChatJid, shouldIgnoreJid } from './jid.util.js';
import { extractPhoneFromJid } from './phone.util.js';

export type InboundChat = {
  /** JID para onde a resposta deve ser enviada. */
  replyJid: string;
  /** Chave estável da conversa (telefone quando disponível, senão o JID). */
  conversationKey: string;
};

/**
 * Resolve destino e chave de conversa para mensagens inbound em chat privado.
 */
export function resolveInboundChat(message: WAMessage): InboundChat | null {
  const remoteJid = message.key.remoteJid;
  if (!remoteJid || shouldIgnoreJid(remoteJid) || !isPersonalChatJid(remoteJid)) {
    return null;
  }

  const phoneFromSenderPn = message.key.senderPn
    ? extractPhoneFromJid(message.key.senderPn)
    : null;
  const phoneFromRemote = extractPhoneFromJid(remoteJid);

  return {
    replyJid: remoteJid,
    conversationKey: phoneFromSenderPn ?? phoneFromRemote ?? remoteJid,
  };
}
