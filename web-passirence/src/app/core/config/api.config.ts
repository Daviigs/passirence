import { environment } from '../../../environments/environment';

/** Base da API Go, vinda do environment do build (sem barra no fim). */
export const API_BASE_URL = environment.apiUrl.replace(/\/+$/, '');
