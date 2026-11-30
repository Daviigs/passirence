import type { Environment } from './environment.model';

/** Desenvolvimento (ng serve / npm start): APIs rodando na máquina local. */
export const environment: Environment = {
  production: false,
  apiUrl: 'http://localhost:8080',
  whatsappApiUrl: 'http://localhost:3001',
  whatsappApiKey: '',
};
