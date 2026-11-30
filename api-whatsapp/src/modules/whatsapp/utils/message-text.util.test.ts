import type { WAMessage } from '@whiskeysockets/baileys';
import { describe, expect, it } from 'vitest';
import { extractInboundText } from './message-text.util.js';

describe('extractInboundText', () => {
  it('extrai conversation', () => {
    const message = {
      message: { conversation: 'Oi' },
    } as WAMessage;

    expect(extractInboundText(message)).toBe('Oi');
  });

  it('extrai legenda de imagem', () => {
    const message = {
      message: { imageMessage: { caption: 'ATENDENTE' } },
    } as WAMessage;

    expect(extractInboundText(message)).toBe('ATENDENTE');
  });

  it('retorna null para mensagem sem texto', () => {
    const message = {
      message: { audioMessage: {} },
    } as WAMessage;

    expect(extractInboundText(message)).toBeNull();
  });
});
