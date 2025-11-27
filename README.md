# Tudu

A simple and efficient command-line todo manager written in Go. Tudu helps you organize your tasks with multiple todo lists, each containing items that can be marked as completed.

## Features

- 📝 Create multiple todo lists
- ✅ Add items to any list
- 📋 List all items in a specific list
- 🗂️ View all available lists
- ✔️ Mark items as completed
- 💾 Persistent storage using JSON files

## Installation

### From Source

1. Clone the repository:
```bash
git clone <repository-url>
cd tudu
```

2. Build the application:
```bash
go build -o tudu .
```

3. Move the binary to your PATH (optional):
```bash
sudo mv tudu /usr/local/bin/
```

## Usage

### Create a new todo list
```bash
tudu add-list <list-name>
```

Example:
```bash
tudu add-list work
tudu add-list personal
```

### Add items to a list
```bash
tudu add-item <list-name> <item-title>
```

Example:
```bash
tudu add-item work "Finish project documentation"
tudu add-item personal "Buy groceries"
```

### List all available lists
```bash
tudu ls
```

### List items in a specific list
```bash
tudu ls <list-name>
```

Example:
```bash
tudu ls work
```

### Mark an item as completed
```bash
tudu mark-done <list-name> <item-id>
```

Example:
```bash
tudu mark-done work 1
```

## Data Storage

Tudu stores your todo data in a JSON file named `.tudu-todos.json` in the current working directory. This file is created automatically when you first use the application.

## Examples

### Complete Workflow

```bash
# Create a new list for work tasks
tudu add-list work

# Add some items to the work list
tudu add-item work "Write project proposal"
tudu add-item work "Review code changes"
tudu add-item work "Update documentation"

# View all lists
tudu ls

# View items in the work list
tudu ls work

# Mark the first item as completed
tudu mark-done work 1

# View the updated list
tudu ls work
```

### Output Examples

```bash
$ tudu ls
Available todo lists:
- work (3 items)
- personal (2 items)

$ tudu ls work
Todo list: work
[1] ✓ Write project proposal
[2]   Review code changes
[3]   Update documentation
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Built With

- [Go](https://golang.org/) - The programming language
- [Cobra](https://github.com/spf13/cobra) - A powerful CLI framework for Go