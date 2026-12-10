import { renderMarkdown } from '$lib/docs/markdown';
import { getSoftwareMetadata, project } from '$lib/site.server';
import type { PageServerLoad } from './$types';

const QUICKSTART_SNIPPET = `\`\`\`go title="examples/hello/main.go (excerpt)"
cfg := opsocket.DefaultConfig()
cfg.AllowAnonymous = true
socket := opsocket.New(cfg)
if err := socket.Register("Hello", &hello{}); err != nil {
	log.Fatal(err)
}
if *generate {
	_ = socket.WriteTypeScript(os.Stdout, opsocket.TypeScriptSchema{
		Events: map[string]any{"hello.greeted": greeting{}},
	})
	return
}
\`\`\``;

export const load: PageServerLoad = async () => {
	const { html } = await renderMarkdown(QUICKSTART_SNIPPET);
	return {
		quickstartHtml: html,
		description: project.description,
		softwareMetadata: getSoftwareMetadata()
	};
};
