package scaffolder

import (
	"fmt"
	"os"
	"path/filepath"
)

func Init(name string) error {
	if _, err := os.Stat(name); !os.IsNotExist(err) {
		return fmt.Errorf("directory '%s' already exists", name)
	}

	dirs := []string{
		filepath.Join(name, "dist"),
		filepath.Join(name, "components"),
		filepath.Join(name, "templates"),
		filepath.Join(name, "static"),
		filepath.Join(name, "layouts"),
		filepath.Join(name, ".thispage"), // For bin storage
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	files := map[string]string{
		// 1. Layout
		filepath.Join(name, "layouts/main.html"): `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Lean SSG Demo</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <link rel="stylesheet" href="/static/output.css">
</head>
<body class="bg-gray-50 min-h-screen text-gray-800">
    {{ slot "content" }}
</body>
</html>`,

		// 2. CSS
		filepath.Join(name, "static/input.css"): "@import \"tailwindcss\";\n",

		// 3. Component: Button (Leaf component)
		filepath.Join(name, "components/button.html"): `<button class="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition shadow-sm font-medium">
    {{ prop "label" }}
</button>`,

		// 4. Component: Card (Recursive demonstration - includes the button)
		filepath.Join(name, "components/card.html"): `<div class="bg-white p-6 rounded-xl shadow-md border border-gray-100 flex flex-col h-full">
    <div class="mb-4">
        <h2 class="text-xl font-bold mb-2 text-gray-900">{{ prop "title" }}</h2>
        <p class="text-gray-600 leading-relaxed">{{ prop "description" }}</p>
    </div>

    <div class="mt-auto pt-4 border-t border-gray-100 flex justify-end">
        {{ include "./components/button.html" label="Read More" }}
    </div>
</div>`,

		// 5. Template: Index (Uses the Card, which uses the Button)
		filepath.Join(name, "templates/index.html"): `{{ layout "./layouts/main.html" }}

{{ block "content" }}
    <main class="max-w-5xl mx-auto py-16 px-6">
        <header class="mb-12 text-center">
            <h1 class="text-4xl font-extrabold text-gray-900 mb-4 tracking-tight">Lean SSG</h1>
            <p class="text-lg text-gray-600 max-w-2xl mx-auto">
                This project demonstrates the <code class="bg-gray-200 px-1 py-0.5 rounded text-sm text-gray-800 font-mono">include</code> directive's recursive nature.
                The cards below are components that internally include button components.
            </p>
        </header>

        <section class="grid md:grid-cols-2 gap-8">
            {{ include "./components/card.html" title="Recursive Composition" description="This card component is defined in components/card.html. It parses its own tokens and encounters an include directive for the button component." }}

            {{ include "./components/card.html" title="Atomic Design" description="By breaking interfaces into small atoms (buttons) and molecules (cards), you can build consistent organisms (pages) with ease." }}
        </section>

        <section class="mt-16 text-center border-t border-gray-200 pt-8">
            <p class="mb-6 text-sm text-gray-500 font-medium uppercase tracking-wide">Standalone Component Usage</p>
            {{ include "./components/button.html" label="I am a standalone button" }}
        </section>
    </main>
{{ endblock }}

{{ endlayout }}`,
	}

	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return err
		}
	}
	return nil
}
