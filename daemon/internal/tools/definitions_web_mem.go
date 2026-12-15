package tools

func webMemoryAndUIToolDefinitions() []map[string]any {
	return []map[string]any{
		{
			"type":        "function",
			"name":        "memory_save",
			"description": "Save a persistent memory (user preferences, project architecture, important facts, or decisions) to ~/.panj/memory/memories.json. Defaults to the active workspace so project notes stay isolated; pass scope='global' only for user-wide preferences.",
			"function": map[string]any{
				"name":        "memory_save",
				"description": "Save a persistent memory (user preferences, project architecture, important facts, or decisions) to ~/.panj/memory/memories.json. Defaults to the active workspace so project notes stay isolated; pass scope='global' only for user-wide preferences.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"key": map[string]any{
							"type":        "string",
							"description": "Short identifier or topic key for this memory (e.g. user_stack_preference, project_architecture_notes).",
						},
						"content": map[string]any{
							"type":        "string",
							"description": "Full information or fact to remember across sessions.",
						},
						"category": map[string]any{
							"type":        "string",
							"description": "Category for this memory: 'preference', 'project', 'fact', 'decision', 'architecture'.",
						},
						"scope": map[string]any{
							"type":        "string",
							"description": "Memory scope: 'workspace' (tied strictly to current workspace) or 'global' (applies to all workspaces, use only for user-wide preferences). Default is 'workspace'.",
						},
					},
					"required": []string{"key", "content"},
				},
			},
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"key": map[string]any{
						"type":        "string",
						"description": "Short identifier or topic key for this memory (e.g. user_stack_preference, project_architecture_notes).",
					},
					"content": map[string]any{
						"type":        "string",
						"description": "Full information or fact to remember across sessions.",
					},
					"category": map[string]any{
						"type":        "string",
						"description": "Category for this memory: 'preference', 'project', 'fact', 'decision', 'architecture'.",
					},
					"scope": map[string]any{
						"type":        "string",
						"description": "Memory scope: 'workspace' (tied strictly to current workspace) or 'global' (applies to all workspaces, use only for user-wide preferences). Default is 'workspace'.",
					},
				},
				"required": []string{"key", "content"},
			},
		},
		{
			"type":        "function",
			"name":        "memory_recall",
			"description": "Search and recall persistent cross-session memories from ~/.panj/memory/memories.json across all past sessions.",
			"function": map[string]any{
				"name":        "memory_recall",
				"description": "Search and recall persistent cross-session memories from ~/.panj/memory/memories.json across all past sessions.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"query": map[string]any{
							"type":        "string",
							"description": "Search query to filter memories by key, content, category, or tags. Leave empty to list all memories.",
						},
						"category": map[string]any{
							"type":        "string",
							"description": "Optional category filter: 'preference', 'project', 'fact', 'decision', 'architecture'.",
						},
					},
				},
			},
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "Search query to filter memories by key, content, category, or tags. Leave empty to list all memories.",
					},
					"category": map[string]any{
						"type":        "string",
						"description": "Optional category filter: 'preference', 'project', 'fact', 'decision', 'architecture'.",
					},
				},
			},
		},
		{
			"type":        "function",
			"name":        "memory_delete",
			"description": "Delete a persistent memory entry by key or ID.",
			"function": map[string]any{
				"name":        "memory_delete",
				"description": "Delete a persistent memory entry by key or ID.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"key": map[string]any{
							"type":        "string",
							"description": "The key or ID of the memory entry to delete.",
						},
					},
					"required": []string{"key"},
				},
			},
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"key": map[string]any{
						"type":        "string",
						"description": "The key or ID of the memory entry to delete.",
					},
				},
				"required": []string{"key"},
			},
		},
		{
			"type":        "function",
			"name":        "web_search",
			"description": "Search the live web (via DuckDuckGo) for up-to-date information, documentation, libraries, or answers. Returns titles, URLs, and text snippets.",
			"function": map[string]any{
				"name":        "web_search",
				"description": "Search the live web (via DuckDuckGo) for up-to-date information, documentation, libraries, or answers. Returns titles, URLs, and text snippets.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"query": map[string]any{
							"type":        "string",
							"description": "The search query string.",
						},
						"max_results": map[string]any{
							"type":        "integer",
							"description": "Maximum number of search results to return (default: 6).",
						},
					},
					"required": []string{"query"},
				},
			},
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "The search query string.",
					},
					"max_results": map[string]any{
						"type":        "integer",
						"description": "Maximum number of search results to return (default: 6).",
					},
				},
				"required": []string{"query"},
			},
		},
		{
			"type":        "function",
			"name":        "read_url",
			"description": "Fetch and read the text/markdown content of any public web URL (HTTP/HTTPS documentation, articles, APIs, GitHub pages).",
			"function": map[string]any{
				"name":        "read_url",
				"description": "Fetch and read the text/markdown content of any public web URL (HTTP/HTTPS documentation, articles, APIs, GitHub pages).",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"url": map[string]any{
							"type":        "string",
							"description": "The public HTTP or HTTPS web URL to fetch and parse.",
						},
					},
					"required": []string{"url"},
				},
			},
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"url": map[string]any{
						"type":        "string",
						"description": "The public HTTP or HTTPS web URL to fetch and parse.",
					},
				},
				"required": []string{"url"},
			},
		},
		{
			"type":        "function",
			"name":        "mcp_status",
			"description": "Check the live connection status, configured servers, and available tools of all Model Context Protocol (MCP) servers (e.g. rea, filesystem, github, fetch).",
			"function": map[string]any{
				"name":        "mcp_status",
				"description": "Check the live connection status, configured servers, and available tools of all Model Context Protocol (MCP) servers (e.g. rea, filesystem, github, fetch).",
				"parameters": map[string]any{
					"type":       "object",
					"properties": map[string]any{},
				},
			},
			"parameters": map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			"type":        "function",
			"name":        "ask_question",
			"description": "Ask the user one or more interactive multiple-choice questions with optional custom text input to clarify requirements, select implementation choices, or resolve ambiguities before taking action.",
			"function": map[string]any{
				"name":        "ask_question",
				"description": "Ask the user one or more interactive multiple-choice questions with optional custom text input to clarify requirements, select implementation choices, or resolve ambiguities before taking action.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"questions": map[string]any{
							"type":        "array",
							"description": "List of interactive questions to present to the user.",
							"items": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"question": map[string]any{
										"type":        "string",
										"description": "The question prompt to display to the user.",
									},
									"options": map[string]any{
										"type":        "array",
										"description": "Selectable choices for the user (at least 2 choices).",
										"items": map[string]any{
											"type": "string",
										},
									},
									"is_multi_select": map[string]any{
										"type":        "boolean",
										"description": "Set to true to allow multiple choices to be selected.",
									},
								},
								"required": []string{"question", "options"},
							},
						},
					},
					"required": []string{"questions"},
				},
			},
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"questions": map[string]any{
						"type":        "array",
						"description": "List of interactive questions to present to the user.",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"question": map[string]any{
									"type":        "string",
									"description": "The question prompt to display to the user.",
								},
								"options": map[string]any{
									"type":        "array",
									"description": "Selectable choices for the user (at least 2 choices).",
									"items": map[string]any{
										"type": "string",
									},
								},
								"is_multi_select": map[string]any{
									"type":        "boolean",
									"description": "Set to true to allow multiple choices to be selected.",
								},
							},
							"required": []string{"question", "options"},
						},
					},
				},
				"required": []string{"questions"},
			},
		},
		{
			"type":        "function",
			"name":        "propose_plan",
			"description": "Propose an architectural or implementation plan to the user for formal approval before making code modifications or in Plan mode. Automatically generates or updates PLAN.md in the workspace and pauses until approved or given feedback.",
			"function": map[string]any{
				"name":        "propose_plan",
				"description": "Propose an architectural or implementation plan to the user for formal approval before making code modifications or in Plan mode. Automatically generates or updates PLAN.md in the workspace and pauses until approved or given feedback.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"title": map[string]any{
							"type":        "string",
							"description": "Descriptive title for the implementation plan.",
						},
						"summary": map[string]any{
							"type":        "string",
							"description": "Executive summary of the proposed solution and architecture.",
						},
						"steps": map[string]any{
							"type":        "array",
							"description": "Numbered or sequenced action steps to be executed.",
							"items": map[string]any{
								"type": "string",
							},
						},
						"open_questions": map[string]any{
							"type":        "array",
							"description": "Optional open questions or risks for the user's attention.",
							"items": map[string]any{
								"type": "string",
							},
						},
					},
					"required": []string{"title", "summary", "steps"},
				},
			},
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"title": map[string]any{
						"type":        "string",
						"description": "Descriptive title for the implementation plan.",
					},
					"summary": map[string]any{
						"type":        "string",
						"description": "Executive summary of the proposed solution and architecture.",
					},
					"steps": map[string]any{
						"type":        "array",
						"description": "Numbered or sequenced action steps to be executed.",
						"items": map[string]any{
							"type": "string",
						},
					},
					"open_questions": map[string]any{
						"type":        "array",
						"description": "Optional open questions or risks for the user's attention.",
						"items": map[string]any{
							"type": "string",
						},
					},
				},
				"required": []string{"title", "summary", "steps"},
			},
		},
		{
			"type":        "function",
			"name":        "render_ui_widget",
			"description": "Render an interactive HTML/CSS/SVG/JS visual widget or rich formatted UI card directly inside the chat feed (tables, dashboards, charts, comparisons, diagrams, or styled documents). Rendered safely inside a sandboxed dark-theme iframe.",
			"function": map[string]any{
				"name":        "render_ui_widget",
				"description": "Render an interactive HTML/CSS/SVG/JS visual widget or rich formatted UI card directly inside the chat feed (tables, dashboards, charts, comparisons, diagrams, or styled documents). Rendered safely inside a sandboxed dark-theme iframe.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"title": map[string]any{
							"type":        "string",
							"description": "Short title displayed in the widget card header.",
						},
						"html": map[string]any{
							"type":        "string",
							"description": "Self-contained HTML/CSS/SVG/JS fragment or document to render inside the sandboxed dark-theme widget container.",
						},
						"height": map[string]any{
							"type":        "integer",
							"description": "Optional initial height in pixels (default 320, auto-resizes to fit content).",
						},
					},
					"required": []string{"title", "html"},
				},
			},
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"title": map[string]any{
						"type":        "string",
						"description": "Short title displayed in the widget card header.",
					},
					"html": map[string]any{
						"type":        "string",
						"description": "Self-contained HTML/CSS/SVG/JS fragment or document to render inside the sandboxed dark-theme widget container.",
					},
					"height": map[string]any{
						"type":        "integer",
						"description": "Optional initial height in pixels (default 320, auto-resizes to fit content).",
					},
				},
				"required": []string{"title", "html"},
			},
		},
	}
}
