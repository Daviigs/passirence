import type { WAMessage, WASocket } from '@whiskeysockets/baileys';
import { logger } from '../../../shared/logger/index.js';
import { sentMessageStore } from '../sessions/sent-message.store.js';
import { conversationStateService } from '../services/conversation-state.service.js';
import { resolveAutoReply } from '../services/auto-reply.service.js';
import { extractInboundText, resolveInboundChat } from '../utils/index.js';

export async function handleIncomingMessages(
  socket: WASocket,
  messages: WAMessage[],
): Promise<void> {
  for (const message of messages) {
    try {
      await processIncomingMessage(socket, message);
    } catch (error) {
      logger.error({ error, messageId: message.key.id }, 'Erro ao processar mensagem recebida');
    }
  }
}

async function processIncomingMessage(socket: WASocket, message: WAMessage): Promise<void> {
  if (message.key.fromMe) return;

  const chat = resolveInboundChat(message);
  if (!chat) {
    logger.debug(
      { remoteJid: message.key.remoteJid, messageId: message.key.id },
      'Mensagem inbound ignorada (não é chat privado)',
    );
    return;
  }

  const { replyJid, conversationKey } = chat;

  if (conversationStateService.isHumanSupportActive(conversationKey)) {
    logger.debug({ conversationKey, replyJid }, 'Auto-reply ignorado (atendimento humano ativo)');
    return;
  }

  const inboundText = extractInboundText(message);
  const decision = resolveAutoReply(inboundText);

  if (decision.kind === 'human_support') {
    conversationStateService.startHumanSupport(conversationKey);
  }

  const sent = await socket.sendMessage(replyJid, { text: decision.text });
  if (!sent?.key || !sent.message) {
    logger.error({ replyJid, conversationKey }, 'Falha ao enviar auto-reply (resposta vazia)');
    return;
  }

  sentMessageStore.set(sent.key, sent.message);

  logger.info(
    {
      conversationKey,
      replyJid,
      messageId: sent.key.id,
      replyKind: decision.kind,
      pid: process.pid,
    },
    'Auto-reply enviado',
  );
}
