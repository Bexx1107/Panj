package tools

func execAndGitToolDefinitions() []map[string]any {
	return []map[string]any{
		{
			"type":        "function",
			"name":        "run_command",
			"description": "Execute a shell command inside the workspace directory. Commands are cheap to run and their errors are informative: run the straightforward command rather than perfecting it mentally first, and adjust from what it prints. Do not use run_command for file reading/editing/searching when read_file, edit_file, write_file, grep_search, or find_by_name can do the job. Do not sleep between commands or poll in a sleep loop â€” diagnose the root cause.",
			"function": map[string]any{
				"name":        "run_command",
				"description": "Execute a shell command inside the workspace directory. Commands are cheap to run and their errors are informative: run the straightforward command rather than perfecting it mentally first, and adjust from what it prints. Do not use run_command for file reading/editing/searching when read_file, edit_file, write_file, grep_search, or find_by_name can do the job. Do not sleep between commands or poll in a sleep loop â€” diagnose the root cause.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"command": map[string]any{
							"type":        "string",
							"description": "The command string to execute.",
						},
						"cwd": map[string]any{
							"type":        "string",
							"description": "Optional relative working directory within the workspace.",
						},
						"timeout_seconds": map[string]any{
							"type":        "integer",
							"description": "Optional timeout in seconds for long builds/tests (default 120s, up to 1800s).",
						},
						"is_background": map[string]any{
							"type":        "boolean",
							"description": "Optional. If true, runs asynchronously in background and returns task_id immediately.",
						},
					},
					"required": []string{"command"},
				},
			},
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"command": map[string]any{
						"type":        "string",
						"description": "The command string to execute.",
					},
					"cwd": map[string]any{
						"type":        "string",
						"description": "Optional relative working directory within the workspace.",
					},
					"timeout_seconds": map[string]any{
						"type":        "integer",
						"description": "Optional timeout in seconds for long builds/tests (default 120s, up to 1800s).",
					},
					"is_background": map[string]any{
						"type":        "boolean",
						"description": "Optional. If true, runs asynchronously in background and returns task_id immediately.",
					},
				},
				"required": []string{"command"},
			},
		},
		{
			"type":        "function",
			"name":        "start_task",
			"description": "Start a long-running process in the background (asynchronous execution) and return immediately with a task_id.",
			"function": map[string]any{
				"name":        "start_task",
				"description": "Start a long-running process in the background (asynchronous execution) and return immediately with a task_id.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"command": map[string]any{
							"type":        "string",
							"description": "The command string to execute in the background.",
						},
						"cwd": map[string]any{
							"type":        "string",
							"description": "Optional relative working directory within the workspace.",
						},
					},
					"required": []string{"command"},
				},
			},
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"command": map[string]any{
						"type":        "string",
						"description": "The command string to execute in the background.",
					},
					"cwd": map[string]any{
						"type":        "string",
						"description": "Optional relative working directory within the workspace.",
					},
				},
				"required": []string{"command"},
			},
		},
		{
			"type":        "function",
			"name":        "poll_task",
			"description": "Check the status, running state, exit code, and recent log output of a background task.",
			"function": map[string]any{
				"name":        "poll_task",
				"description": "Check the status, running state, exit code, and recent log output of a background task.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"task_id": map[string]any{
							"type":        "string",
							"description": "The task_id returned by start_task or run_command (with is_background: true).",
						},
					},
					"required": []string{"task_id"},
				},
			},
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"task_id": map[string]any{
						"type":        "string",
						"description": "The task_id returned by start_task or run_command (with is_background: true).",
					},
				},
				"required": []string{"task_id"},
			},
		},
		{
			"type":        "function",
			"name":        "cancel_task",
			"description": "Terminate a running background task process.",
			"function": map[string]any{
				"name":        "cancel_task",
				"description": "Terminate a running background task process.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"task_id": map[string]any{
							"type":        "string",
							"description": "The task_id to terminate.",
						},
					},
					"required": []string{"task_id"},
				},
			},
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"task_id": map[string]any{
						"type":        "string",
						"description": "The task_id to terminate.",
					},
				},
				"required": []string{"task_id"},
			},
		},
		{
			"type":        "function",
			"name":        "git_status",
			"description": "Check current git branch, dirty status, and changed files.",
			"function": map[string]any{
				"name":        "git_status",
				"description": "Check current git branch, dirty status, and changed files.",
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
			"name":        "git_diff",
			"description": "Show uncommitted git diff against HEAD in the workspace.",
			"function": map[string]any{
				"name":        "git_diff",
				"description": "Show uncommitted git diff against HEAD in the workspace.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path": map[string]any{
							"type":        "string",
							"description": "Optional specific file path to inspect.",
						},
					},
				},
			},
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Optional specific file path to inspect.",
					},
				},
			},
		},
		{
			"type":        "function",
			"name":        "invoke_subagent",
			"description": "Spawn one or more specialized subagents concurrently in parallel goroutines ('research' for fast read-only codebase exploration, 'coder' for targeted implementation, 'tester' for independent test/build verification). Subagents cannot see your conversation â€” make every subagent prompt self-contained with exact file paths, line numbers, and what 'done' looks like.",
			"function": map[string]any{
				"name":        "invoke_subagent",
				"description": "Spawn one or more specialized subagents concurrently in parallel goroutines ('research' for fast read-only codebase exploration, 'coder' for targeted implementation, 'tester' for independent test/build verification). Subagents cannot see your conversation â€” make every subagent prompt self-contained with exact file paths, line numbers, and what 'done' looks like.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"subagents": map[string]any{
							"type":        "array",
							"description": "List of specialized subagents to spawn concurrently.",
							"items": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"role": map[string]any{
										"type":        "string",
										"description": "A 2-5 word description of the subagent's role, e.g. 'Go HTTP API Server Engineer', 'Frontend UI Engineer', 'Database Debugger'.",
									},
									"prompt": map[string]any{
										"type":        "string",
										"description": "A clear, actionable task description for the subagent. Be specific about what files to inspect/edit and what to return.",
									},
									"model": map[string]any{
										"type":        "string",
										"description": "Optional model override or 'inherit' (default uses the active model).",
									},
									"type_name": map[string]any{
										"type":        "string",
										"description": "Subagent type ('self', 'research', 'coder', 'tester'). Defaults to 'self'.",
									},
									"max_turns": map[string]any{
										"type":        "integer",
										"description": "Optional maximum turns/iterations allocated to this subagent (defaults to 300). Set higher for complex building/refactoring tasks.",
									},
								},
								"required": []string{"role", "prompt"},
							},
						},
						"ask_user": map[string]any{
							"type":        "boolean",
							"description": "Set to true when the user asks to choose/approve the model(s) for the subagents before spawning, or when you want the user to pick models in the UI.",
						},
					},
					"required": []string{"subagents"},
				},
			},
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"subagents": map[string]any{
						"type":        "array",
						"description": "List of specialized subagents to spawn concurrently.",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"role": map[string]any{
									"type":        "string",
									"description": "A 2-5 word description of the subagent's role, e.g. 'Go HTTP API Server Engineer', 'Frontend UI Engineer', 'Database Debugger'.",
								},
								"prompt": map[string]any{
									"type":        "string",
									"description": "A clear, actionable task description for the subagent. Be specific about what files to inspect/edit and what to return.",
								},
								"model": map[string]any{
									"type":        "string",
									"description": "Optional model override or 'inherit' (default uses the active model).",
								},
								"type_name": map[string]any{
									"type":        "string",
									"description": "Subagent type ('self', 'research', 'coder', 'tester'). Defaults to 'self'.",
								},
								"max_turns": map[string]any{
									"type":        "integer",
									"description": "Optional maximum turns/iterations allocated to this subagent (defaults to 300). Set higher for complex building/refactoring tasks.",
								},
							},
							"required": []string{"role", "prompt"},
						},
					},
					"ask_user": map[string]any{
						"type":        "boolean",
						"description": "Set to true when the user asks to choose/approve the model(s) for the subagents before spawning, or when you want the user to pick models in the UI.",
					},
				},
				"required": []string{"subagents"},
			},
		},
	}
}
