import type { WAMessage } from '@whiskeysockets/baileys';
import { extractMessageContent, getContentType } from '@whiskeysockets/baileys';

/**
 * Extrai texto de mensagens inbound quando disponível (texto, legenda, respostas de botão).
 * Retorna null para mídia sem texto — ainda entra no fluxo de auto-reply como não-ATENDENTE.
 */
export function extractInboundText(message: WAMessage): string | null {
  if (!message.message) {
    return null;
  }

  const content = extractMessageContent(message.message);
  if (!content) {
    return null;
  }

  const type = getContentType(content);
  if (!type) {
    return null;
  }

  switch (type) {
    case 'conversation':
      return content.conversation ?? null;
    case 'extendedTextMessage':
      return content.extendedTextMessage?.text ?? null;
    case 'imageMessage':
      return content.imageMessage?.caption ?? null;
    case 'videoMessage':
      return content.videoMessage?.caption ?? null;
    case 'documentMessage':
      return content.documentMessage?.caption ?? null;
    case 'buttonsResponseMessage':
      return (
        content.buttonsResponseMessage?.selectedDisplayText ??
        content.buttonsResponseMessage?.selectedButtonId ??
        null
      );
    case 'listResponseMessage':
      return (
        content.listResponseMessage?.title ??
        content.listResponseMessage?.singleSelectReply?.selectedRowId ??
        null
      );
    default:
      return null;
  }
}
