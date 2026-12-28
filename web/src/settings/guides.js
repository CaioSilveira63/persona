// How to add the MCP link in each app. Menu names are the apps' own and can
// change (checked December 2026).
export const guides = [
  {
    title: 'Claude (web, desktop and phone)',
    steps: () => [
      { text: 'On claude.ai, open Customize, then Connectors.', code: 'https://claude.ai/customize/connectors' },
      { text: 'Choose "+ Add", then "Add custom connector", paste the link and continue.' },
      { text: 'Keep the sign-in method as OAuth, add it, then press Connect.' },
      { text: 'On the Persona page that opens, type a name such as Claude and allow access.' },
    ],
  },
  {
    title: 'ChatGPT',
    steps: () => [
      { text: 'On the web, open the plugins page. Custom servers may need developer mode, depending on your plan.', code: 'https://chatgpt.com/plugins' },
      { text: 'Press "+", choose "Add custom MCP server", and paste the link as the server URL.' },
      { text: 'Choose OAuth, accept the warning and create the plugin, then install it.' },
      { text: 'On the Persona page that opens, type a name such as GPT and allow access.' },
    ],
  },
  {
    title: 'Claude Code',
    steps: (link) => [
      { text: 'Add the server:', code: `claude mcp add --transport http --scope user persona ${link}` },
      { text: 'Sign in (a browser opens, where you name the connection):', code: 'claude mcp login persona' },
    ],
  },
  {
    title: 'Codex',
    steps: (link) => [
      { text: 'Add the server:', code: `codex mcp add persona --url ${link}` },
      { text: 'Sign in (a browser opens, where you name the connection):', code: 'codex mcp login persona' },
    ],
  },
];
