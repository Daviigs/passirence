import { describe, expect, it } from 'vitest';
import { environment as dev } from '../../../environments/environment.development';
import { API_BASE_URL } from './api.config';
import { WHATSAPP_API_BASE_URL } from './whatsapp-api.config';

describe('configuração por ambiente', () => {
  it('desenvolvimento aponta para as APIs locais', () => {
    expect(dev.production).toBe(false);
    expect(dev.apiUrl).toBe('http://localhost:8080');
    expect(dev.whatsappApiUrl).toBe('http://localhost:3001');
  });

  it('os testes usam o environment de desenvolvimento, e as bases vêm sem barra no fim', () => {
    expect(API_BASE_URL).toBe(dev.apiUrl);
    expect(WHATSAPP_API_BASE_URL).toBe(dev.whatsappApiUrl);
    expect(API_BASE_URL.endsWith('/')).toBe(false);
    expect(WHATSAPP_API_BASE_URL.endsWith('/')).toBe(false);
  });
});
