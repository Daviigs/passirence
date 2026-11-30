const HUMAN_SUPPORT_TTL_MS = 6 * 60 * 60 * 1000;

/**
 * Estado em memória das conversas em atendimento humano.
 */
class ConversationStateService {
  private readonly humanSupportUntil = new Map<string, number>();

  isHumanSupportActive(phone: string): boolean {
    this.purgeExpired();

    const expiresAt = this.humanSupportUntil.get(phone);
    if (expiresAt === undefined) {
      return false;
    }

    if (Date.now() >= expiresAt) {
      this.humanSupportUntil.delete(phone);
      return false;
    }

    return true;
  }

  startHumanSupport(phone: string): void {
    this.purgeExpired();
    this.humanSupportUntil.set(phone, Date.now() + HUMAN_SUPPORT_TTL_MS);
  }

  clear(): void {
    this.humanSupportUntil.clear();
  }

  private purgeExpired(): void {
    const now = Date.now();
    for (const [phone, expiresAt] of this.humanSupportUntil) {
      if (now >= expiresAt) {
        this.humanSupportUntil.delete(phone);
      }
    }
  }
}

export const conversationStateService = new ConversationStateService();
