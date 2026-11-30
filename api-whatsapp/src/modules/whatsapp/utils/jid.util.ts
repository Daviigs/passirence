/**
 * Verifica se o JID é de grupo, broadcast ou status.
 */
export function shouldIgnoreJid(jid: string | undefined | null): boolean {
  if (!jid) return true;

  return (
    jid.endsWith('@g.us') ||
    jid.endsWith('@broadcast') ||
    jid === 'status@broadcast' ||
    jid.endsWith('@newsletter')
  );
}

/** Chat privado 1:1 (PN ou LID — formato usado pelo WhatsApp multi-dispositivo). */
export function isPersonalChatJid(jid: string): boolean {
  return jid.endsWith('@s.whatsapp.net') || jid.endsWith('@lid');
}
