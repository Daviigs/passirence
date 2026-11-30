/** Configuração do front por ambiente (o arquivo é trocado pelo angular.json). */
export interface Environment {
  production: boolean;
  /** Endereço da API Go, sem barra no fim (ex.: http://localhost:8080). */
  apiUrl: string;
  /** Endereço da API WhatsApp, sem barra no fim (ex.: http://localhost:3001). */
  whatsappApiUrl: string;
  /**
   * Header X-API-Key da API WhatsApp (o mesmo API_KEY dela). Vazio: não manda o header.
   * Atenção: tudo o que está aqui vai para o bundle público do navegador.
   */
  whatsappApiKey: string;
}
