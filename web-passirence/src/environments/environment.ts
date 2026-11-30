import type { Environment } from './environment.model';

/**
 * Produção (ng build / npm run build). Em desenvolvimento o angular.json troca
 * este arquivo por environment.development.ts.
 *
 * Tudo roda no mesmo domínio (https://barbeariapassirence.com.br): o servidor web
 * (nginx/Caddy) entrega o site em / e repassa, tirando o prefixo,
 *   /api/...           → api-passirence (ex.: /api/servicos → :8080/servicos)
 *   /whatsapp-api/...  → api-whatsapp   (ex.: /whatsapp-api/whatsapp/status → :3001/whatsapp/status)
 */
export const environment: Environment = {
  production: true,
  apiUrl: '/api',
  whatsappApiUrl: '/whatsapp-api',
  whatsappApiKey: '',
};
