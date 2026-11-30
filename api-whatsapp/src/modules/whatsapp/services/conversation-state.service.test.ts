import { afterEach, describe, expect, it, vi } from 'vitest';
import { conversationStateService } from './conversation-state.service.js';

describe('conversationStateService', () => {
  afterEach(() => {
    conversationStateService.clear();
    vi.useRealTimers();
  });

  it('inicia e detecta atendimento humano ativo', () => {
    conversationStateService.startHumanSupport('5511999998888');
    expect(conversationStateService.isHumanSupportActive('5511999998888')).toBe(true);
  });

  it('expira atendimento humano após 6 horas', () => {
    vi.useFakeTimers();
    conversationStateService.startHumanSupport('5511999998888');

    vi.advanceTimersByTime(6 * 60 * 60 * 1000);

    expect(conversationStateService.isHumanSupportActive('5511999998888')).toBe(false);
  });
});
