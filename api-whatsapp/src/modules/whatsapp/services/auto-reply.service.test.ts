import { describe, expect, it } from 'vitest';
import {
  HUMAN_SUPPORT_ACK_MESSAGE,
  WELCOME_AUTO_REPLY_MESSAGE,
  isAtendenteCommand,
  resolveAutoReply,
} from './auto-reply.service.js';

describe('isAtendenteCommand', () => {
  it('aceita variações válidas', () => {
    const valid = ['atendente', 'ATENDENTE', 'Atendente', 'atendente.', 'atendente!', 'atendente?', 'atendente🙂'];
    for (const value of valid) {
      expect(isAtendenteCommand(value)).toBe(true);
    }
  });

  it('rejeita outras mensagens', () => {
    expect(isAtendenteCommand('Oi')).toBe(false);
    expect(isAtendenteCommand('quero atendente')).toBe(false);
    expect(isAtendenteCommand('')).toBe(false);
    expect(isAtendenteCommand(null)).toBe(false);
  });
});

describe('resolveAutoReply', () => {
  it('retorna boas-vindas para mensagens comuns', () => {
    const decision = resolveAutoReply('Tudo bem?');
    expect(decision.kind).toBe('welcome');
    expect(decision.text).toBe(WELCOME_AUTO_REPLY_MESSAGE);
    expect(decision.text).toContain('barbeariapassirence.com.br');
  });

  it('retorna confirmação de atendente humano', () => {
    const decision = resolveAutoReply('atendente!');
    expect(decision.kind).toBe('human_support');
    expect(decision.text).toBe(HUMAN_SUPPORT_ACK_MESSAGE);
  });

  it('retorna boas-vindas quando não há texto (ex.: imagem)', () => {
    const decision = resolveAutoReply(null);
    expect(decision.kind).toBe('welcome');
  });
});
