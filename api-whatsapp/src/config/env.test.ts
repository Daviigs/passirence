import { describe, expect, it } from 'vitest';
import { DEFAULT_DEV_CORS_ORIGIN, parseEnv } from './env.js';

describe('parseEnv', () => {
  it('usa os padrões locais em desenvolvimento', () => {
    const env = parseEnv({});
    expect(env.PORT).toBe(3001);
    expect(env.HOST).toBe('0.0.0.0');
    expect(env.corsOrigins).toEqual([DEFAULT_DEV_CORS_ORIGIN]);
    expect(env.isProduction).toBe(false);
  });

  it('trata variável vazia como não definida', () => {
    expect(parseEnv({ CORS_ORIGIN: '', PORT: '' }).corsOrigins).toEqual([DEFAULT_DEV_CORS_ORIGIN]);
  });

  it('lê porta, host e várias origens do ambiente', () => {
    const env = parseEnv({
      PORT: '4000',
      HOST: '127.0.0.1',
      CORS_ORIGIN: 'https://a.com.br, https://b.com.br',
    });
    expect(env.PORT).toBe(4000);
    expect(env.HOST).toBe('127.0.0.1');
    expect(env.corsOrigins).toEqual(['https://a.com.br', 'https://b.com.br']);
  });

  it('aceita * em desenvolvimento', () => {
    expect(parseEnv({ CORS_ORIGIN: '*' }).corsOrigins).toBe('*');
  });

  it('exige CORS_ORIGIN explícito em produção', () => {
    expect(() => parseEnv({ NODE_ENV: 'production' })).toThrow();
    expect(() => parseEnv({ NODE_ENV: 'production', CORS_ORIGIN: '*' })).toThrow();
    expect(parseEnv({ NODE_ENV: 'production', CORS_ORIGIN: 'https://a.com.br' }).corsOrigins).toEqual([
      'https://a.com.br',
    ]);
  });

  it('recusa porta inválida', () => {
    expect(() => parseEnv({ PORT: '70000' })).toThrow();
    expect(() => parseEnv({ PORT: 'abc' })).toThrow();
  });
});
