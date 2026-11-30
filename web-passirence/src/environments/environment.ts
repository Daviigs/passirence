import type { Environment } from './environment.model';

/**
 * Produção (ng build / npm run build). Em desenvolvimento o angular.json troca
 * este arquivo por environment.development.ts.
 *
 * PREENCHER ANTES DO DEPLOY: os endereços públicos das APIs ainda não foram definidos.
 * Lembre de incluir o domínio do site em CORS_ORIGINS (API Go) e CORS_ORIGIN (API WhatsApp).
 */
export const environment: Environment = {
  production: true,
  apiUrl: 'https://api.SEU-DOMINIO.com.br',
  whatsappApiUrl: 'https://whatsapp.SEU-DOMINIO.com.br',
  whatsappApiKey: '',
};
