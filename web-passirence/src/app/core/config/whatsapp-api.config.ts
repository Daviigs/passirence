import { environment } from '../../../environments/environment';

/** Base da API WhatsApp (Baileys), vinda do environment do build (sem barra no fim). */
export const WHATSAPP_API_BASE_URL = environment.whatsappApiUrl.replace(/\/+$/, '');

/** Opcional: deve coincidir com API_KEY da api-whatsapp quando definido. */
export const WHATSAPP_API_KEY = environment.whatsappApiKey;
