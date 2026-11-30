import path from 'node:path';
import { config } from 'dotenv';
import { z } from 'zod';

config();

/** Origem do front em desenvolvimento (ng serve). Em produção não há padrão. */
export const DEFAULT_DEV_CORS_ORIGIN = 'http://localhost:4200';

const envSchema = z
  .object({
    NODE_ENV: z.enum(['development', 'production', 'test']).default('development'),
    PORT: z.coerce.number().int().positive().max(65535).default(3001),
    HOST: z.string().default('0.0.0.0'),
    /** Origens liberadas, separadas por vírgula. Vazio: localhost:4200 em dev; obrigatório em produção. */
    CORS_ORIGIN: z.string().trim().optional(),
    RATE_LIMIT_WINDOW_MS: z.coerce.number().int().positive().default(60_000),
    RATE_LIMIT_MAX: z.coerce.number().int().positive().default(100),
    API_KEY: z.string().optional(),
    AUTH_STATE_PATH: z.string().default('storage/auth'),
    RECONNECT_MAX_ATTEMPTS: z.coerce.number().int().positive().default(10),
    RECONNECT_DELAY_MS: z.coerce.number().int().positive().default(3000),
  })
  .superRefine((v, ctx) => {
    if (v.NODE_ENV !== 'production') return;
    if (!v.CORS_ORIGIN) {
      ctx.addIssue({
        code: 'custom',
        path: ['CORS_ORIGIN'],
        message: 'CORS_ORIGIN é obrigatório em produção (ex.: https://seu-dominio.com.br)',
      });
    } else if (v.CORS_ORIGIN === '*') {
      ctx.addIssue({
        code: 'custom',
        path: ['CORS_ORIGIN'],
        message: 'CORS_ORIGIN=* não é permitido em produção; liste as origens',
      });
    }
  });

export type Env = ReturnType<typeof parseEnv>;

/** Valida as variáveis e monta a configuração. Lança erro com a lista do que está errado. */
export function parseEnv(source: NodeJS.ProcessEnv) {
  // Variável vazia no .env (ex.: CORS_ORIGIN=) conta como não definida.
  const limpo = Object.fromEntries(Object.entries(source).filter(([, v]) => v !== ''));
  const parsed = envSchema.safeParse(limpo);
  if (!parsed.success) {
    const erro = new Error('Variáveis de ambiente inválidas');
    Object.assign(erro, { campos: parsed.error.flatten().fieldErrors });
    throw erro;
  }

  const data = parsed.data;
  const corsOrigin = data.CORS_ORIGIN || DEFAULT_DEV_CORS_ORIGIN;

  return {
    ...data,
    CORS_ORIGIN: corsOrigin,
    isProduction: data.NODE_ENV === 'production',
    authStatePath: path.resolve(process.cwd(), data.AUTH_STATE_PATH),
    corsOrigins:
      corsOrigin === '*'
        ? ('*' as const)
        : corsOrigin
            .split(',')
            .map((origin) => origin.trim())
            .filter(Boolean),
  };
}

function load() {
  try {
    return parseEnv(process.env);
  } catch (error) {
    console.error('Variáveis de ambiente inválidas:', (error as { campos?: unknown }).campos ?? error);
    process.exit(1);
  }
}

export const env = load();
