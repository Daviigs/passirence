export const WELCOME_AUTO_REPLY_MESSAGE =
  'Olá! Seja bem-vindo à\n' +
  'Barbearia Passirence 💈👊\n\n' +
  'Agende seu horário pelo nosso site ⤵️\n' +
  '🌐 barbeariapassirence.com.br\n\n' +
  'Digite ATENDENTE para falar com um atendente.';

export const HUMAN_SUPPORT_ACK_MESSAGE =
  'Assim que possível um atendente entrará em contato 👨🏾‍💻';

export type AutoReplyDecision =
  | { kind: 'welcome'; text: string }
  | { kind: 'human_support'; text: string };

/**
 * Normaliza texto para detectar o comando ATENDENTE (case-insensitive, ignora pontuação e emoji).
 */
export function isAtendenteCommand(text: string | null | undefined): boolean {
  if (!text) {
    return false;
  }

  const normalized = text
    .trim()
    .toLowerCase()
    .normalize('NFD')
    .replace(/\p{M}/gu, '')
    .replace(/[^\p{L}]/gu, '');

  return normalized === 'atendente';
}

export function resolveAutoReply(text: string | null | undefined): AutoReplyDecision {
  if (isAtendenteCommand(text)) {
    return { kind: 'human_support', text: HUMAN_SUPPORT_ACK_MESSAGE };
  }

  return { kind: 'welcome', text: WELCOME_AUTO_REPLY_MESSAGE };
}
