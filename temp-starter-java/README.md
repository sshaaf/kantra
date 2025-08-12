# {{PROJECT_NAME}}

A Kantra rules project for {{PROJECT_TYPE}} analysis.

## Project Structure

```
{{PROJECT_NAME}}/
├── tests/
│   └── data/
│       └── HelloWorld.java
├── ruleset.yaml
├── rules.yaml
└── rules-test.yaml
```

## Running Analysis

```bash
kantra analyze --rules rules.yaml --input tests/data --output output/
```

## Running Tests

```bash
kantra test rules-test.yaml
```

## Customizing Rules

Edit the `rules.yaml` file to add your own analysis rules.
Edit the `rules-test.yaml` file to add test cases for your rules.

## Supported Conditions

- `hasFile`: Check for file existence and patterns
- `hasContent`: Check file content for specific patterns
- `and`: Combine multiple conditions
- `or`: Alternative conditions
- `not`: Negate conditions

## Examples

See the generated `rules.yaml` and `rules-test.yaml` files for examples.
