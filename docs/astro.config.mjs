// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

// Built by make docs-build (the ci target in .github/workflows/ci.yml). The deploy to GitHub Pages runs
// only when the repository variable DOCS_DEPLOY is "true" (a public repository).
// https://astro.build/config
export default defineConfig({
	site: 'https://infrashift.github.io',
	base: '/gojira',
	integrations: [
		starlight({
			title: 'gojira',
			description:
				'A Jira client in Go: a CLI, a Bubble Tea terminal interface, CUE ticket templates and an MCP server, with secret and style checks on every write.',
			favicon: '/favicon.svg',
			customCss: ['./src/styles/custom.css'],
			social: [
				{
					icon: 'github',
					label: 'GitHub',
					href: 'https://github.com/infrashift/gojira',
				},
			],
			editLink: {
				baseUrl: 'https://github.com/infrashift/gojira/edit/main/docs/',
			},
			sidebar: [
				{
					label: 'Start Here',
					items: [
						{ label: 'Overview', slug: 'docs' },
						{ label: 'Get Started', slug: 'docs/get-started' },
					],
				},
				{
					label: 'Guides',
					items: [
						{ label: 'Terminal Interface', slug: 'docs/guides/tui' },
						{ label: 'CUE Ticket Templates', slug: 'docs/guides/templates' },
						{ label: 'AI Agents over MCP', slug: 'docs/guides/mcp-agents' },
						{ label: 'Content Checks', slug: 'docs/guides/content-checks' },
						{ label: 'Themes', slug: 'docs/guides/themes' },
					],
				},
				{
					label: 'Reference',
					items: [
						{ label: 'CLI', slug: 'docs/reference/cli' },
						{ label: 'MCP Tools and Prompts', slug: 'docs/reference/mcp' },
						{ label: 'Configuration', slug: 'docs/reference/configuration' },
						{ label: 'TUI Keys', slug: 'docs/reference/tui-keys' },
						{ label: 'Make Targets', slug: 'docs/reference/make-targets' },
					],
				},
				{
					label: 'Project',
					collapsed: true,
					items: [
						{ label: 'Architecture', slug: 'docs/project/architecture' },
						{ label: 'Design Decisions', slug: 'docs/project/decisions' },
						{ label: 'Tests and UAT', slug: 'docs/project/testing' },
						{ label: 'Contributor Guide', slug: 'docs/project/contributing' },
						{ label: 'Changelog', slug: 'docs/project/changelog' },
					],
				},
			],
		}),
	],
});
