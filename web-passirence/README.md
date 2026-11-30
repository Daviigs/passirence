# WebPassirence

This project was generated using [Angular CLI](https://github.com/angular/angular-cli) version 21.2.7.

## Development server

To start a local development server, run:

```bash
ng serve
```

Once the server is running, open your browser and navigate to `http://localhost:4200/`. The application will automatically reload whenever you modify any of the source files.

## Endereços das APIs (por ambiente)

Os endereços não ficam no código dos serviços: eles vêm de `src/environments/`.

| Arquivo | Quando é usado | Valores |
|---------|----------------|---------|
| `environment.development.ts` | `npm start` / `ng serve` (e testes) | API Go em `http://localhost:8080`, API WhatsApp em `http://localhost:3001` |
| `environment.ts` | `npm run build` / `ng build` (produção) | Mesmo domínio do site (`https://barbeariapassirence.com.br`): API Go em `/api`, API WhatsApp em `/whatsapp-api` |

Em produção o servidor web (nginx/Caddy) precisa repassar os caminhos, tirando o prefixo:

```nginx
location /api/          { proxy_pass http://127.0.0.1:8080/; }
location /whatsapp-api/ { proxy_pass http://127.0.0.1:3001/; }
```

Tudo o que está nesses arquivos vai para o bundle público, então não coloque segredos lá. Nas APIs, use `CORS_ORIGINS=https://barbeariapassirence.com.br` (API Go) e `CORS_ORIGIN=https://barbeariapassirence.com.br` (API WhatsApp).

## Code scaffolding

Angular CLI includes powerful code scaffolding tools. To generate a new component, run:

```bash
ng generate component component-name
```

For a complete list of available schematics (such as `components`, `directives`, or `pipes`), run:

```bash
ng generate --help
```

## Building

To build the project run:

```bash
ng build
```

This will compile your project and store the build artifacts in the `dist/` directory. By default, the production build optimizes your application for performance and speed.

## Running unit tests

To execute unit tests with the [Vitest](https://vitest.dev/) test runner, use the following command:

```bash
ng test
```

## Running end-to-end tests

For end-to-end (e2e) testing, run:

```bash
ng e2e
```

Angular CLI does not come with an end-to-end testing framework by default. You can choose one that suits your needs.

## Additional Resources

For more information on using the Angular CLI, including detailed command references, visit the [Angular CLI Overview and Command Reference](https://angular.dev/tools/cli) page.
