import type { WAMessage } from '@whiskeysockets/baileys';
import { describe, expect, it } from 'vitest';
import { resolveInboundChat } from './inbound-chat.util.js';

describe('resolveInboundChat', () => {
  it('aceita JID @s.whatsapp.net', () => {
    const chat = resolveInboundChat({
      key: { remoteJid: '5511999998888@s.whatsapp.net', fromMe: false },
    } as WAMessage);

    expect(chat).toEqual({
      replyJid: '5511999998888@s.whatsapp.net',
      conversationKey: '5511999998888',
    });
  });

  it('aceita JID @lid (WhatsApp multi-dispositivo)', () => {
    const chat = resolveInboundChat({
      key: {
        remoteJid: '71262533607518@lid',
        senderPn: '5511999998888@s.whatsapp.net',
        fromMe: false,
      },
    } as WAMessage);

    expect(chat).toEqual({
      replyJid: '71262533607518@lid',
      conversationKey: '5511999998888',
    });
  });

  it('ignora grupos', () => {
    const chat = resolveInboundChat({
      key: { remoteJid: '120363373234897246@g.us', fromMe: false },
    } as WAMessage);

    expect(chat).toBeNull();
  });
});
