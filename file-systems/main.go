package main

import (
	"fmt"
	"strings"
)

type Directory struct {
	name     string
	parent   *Directory
	children map[string]*Directory
}

type FileSystem struct {
	root    *Directory
	current *Directory
}

func NewFileSystem() *FileSystem {
	root := &Directory{
		name:     "",
		parent:   nil,
		children: make(map[string]*Directory),
	}
	return &FileSystem{
		root:    root,
		current: root,
	}
}

func (fs *FileSystem) pwd() string {
	if fs.current == fs.root {
		return "/"
	}

	var path []string
	node := fs.current
	for node.parent != nil {
		path = append([]string{node.name}, path...)
		node = node.parent
	}
	return "/" + strings.Join(path, "/")
}

func (fs *FileSystem) mkdir(name string) {
	if _, exists := fs.current.children[name]; !exists {
		fs.current.children[name] = &Directory{
			name:     name,
			parent:   fs.current,
			children: make(map[string]*Directory),
		}
	}
}

func (fs *FileSystem) cd(path string) error {
	var startDir *Directory

	if strings.HasPrefix(path, "/") {
		startDir = fs.root
		path = strings.TrimPrefix(path, "/")

		if path == "" {
			fs.current = fs.root
			return nil
		}
	} else {
		startDir = fs.current
	}

	parts := strings.Split(path, "/")

	currentNode := startDir

	for _, part := range parts {
		if part == "" {
			continue
		}

		if part == "." {
			continue
		}

		if part == ".." {
			if currentNode.parent != nil {
				currentNode = currentNode.parent
			}
			continue
		}

		if child, exists := currentNode.children[part]; exists {
			currentNode = child
		} else {
			fmt.Errorf("directory not found %s", part)
		}
	}

	fs.current = currentNode
	return nil
}

func main() {
	fmt.Println("=== File System Test Cases ===\n")
	fs := NewFileSystem()

	// Test 1: Check initial state
	fmt.Println("Test 1: Initial state")
	fmt.Printf("pwd: %s\n", fs.pwd())
	fmt.Println("Expected: /\n")

	// Test 2: Create directories at root
	fmt.Println("Test 2: Create directories at root")
	fs.mkdir("home")
	fs.mkdir("var")
	fs.mkdir("tmp")
	fmt.Printf("Created: home, var, tmp\n")
	fmt.Printf("pwd: %s\n", fs.pwd())
	fmt.Println("Expected: /\n")

	// Test 3: Navigate to home
	fmt.Println("Test 3: Navigate to home")
	fs.cd("home")
	fmt.Printf("pwd: %s\n", fs.pwd())
	fmt.Println("Expected: /home\n")

	// Test 4: Create nested directories
	fmt.Println("Test 4: Create nested directories")
	fs.mkdir("user1")
	fs.mkdir("user2")
	fs.mkdir("docs")
	fmt.Printf("Created: user1, user2, docs\n")
	fmt.Printf("pwd: %s\n", fs.pwd())
	fmt.Println("Expected: /home\n")

	// Test 5: Navigate deeper
	fmt.Println("Test 5: Navigate to user1")
	fs.cd("user1")
	fmt.Printf("pwd: %s\n", fs.pwd())
	fmt.Println("Expected: /home/user1\n")

	// Test 6: Create more nested
	fmt.Println("Test 6: Create directories in user1")
	fs.mkdir("projects")
	fs.mkdir("documents")
	fs.cd("projects")
	fmt.Printf("pwd: %s\n", fs.pwd())
	fmt.Println("Expected: /home/user1/projects\n")

	// Test 7: Go back one level with ..
	fmt.Println("Test 7: Go back one level (cd ..)")
	fs.cd("..")
	fmt.Printf("pwd: %s\n", fs.pwd())
	fmt.Println("Expected: /home/user1\n")

	// Test 8: Go back two levels with ../..
	fmt.Println("Test 8: Go back two levels (cd ../..)")
	fs.cd("../..")
	fmt.Printf("pwd: %s\n", fs.pwd())
	fmt.Println("Expected: /\n")

	// Test 9: Navigate with multi-level relative path
	fmt.Println("Test 9: Multi-level relative path (cd home/user2)")
	fs.cd("home/user2")
	fmt.Printf("pwd: %s\n", fs.pwd())
	fmt.Println("Expected: /home/user2\n")

	// Test 10: Absolute path navigation
	fmt.Println("Test 10: Absolute path (cd /var)")
	fs.cd("/var")
	fmt.Printf("pwd: %s\n", fs.pwd())
	fmt.Println("Expected: /var\n")

	// Test 11: Absolute path with nested
	fmt.Println("Test 11: Absolute nested path (cd /home/user1/projects)")
	fs.cd("/home/user1/projects")
	fmt.Printf("pwd: %s\n", fs.pwd())
	fmt.Println("Expected: /home/user1/projects\n")

	// Test 12: Navigate to root with cd /
	fmt.Println("Test 12: Navigate to root (cd /)")
	fs.cd("/")
	fmt.Printf("pwd: %s\n", fs.pwd())
	fmt.Println("Expected: /\n")

	// Test 13: Stay in current with .
	fmt.Println("Test 13: Stay in current (cd .)")
	fs.cd("tmp")
	fs.cd(".")
	fmt.Printf("pwd: %s\n", fs.pwd())
	fmt.Println("Expected: /tmp\n")

	// Test 14: Complex path with . and ..
	fmt.Println("Test 14: Complex path (cd ./../home/./user1)")
	fs.cd("./../home/./user1")
	fmt.Printf("pwd: %s\n", fs.pwd())
	fmt.Println("Expected: /home/user1\n")

	// Test 15: Try going .. from root (should stay at root)
	fmt.Println("Test 15: Go up from root (cd /..)")
	fs.cd("/..")
	fmt.Printf("pwd: %s\n", fs.pwd())
	fmt.Println("Expected: /\n")

	// Test 16: Error case - non-existent directory
	fmt.Println("Test 16: Error case - non-existent directory")
	err := fs.cd("nonexistent")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		fmt.Println("Expected: Error: directory not found: nonexistent")
	}
	fmt.Printf("pwd: %s (should be unchanged)\n", fs.pwd())
	fmt.Println("Expected: /\n")

	// Test 17: Error case - non-existent in path
	fmt.Println("Test 17: Error case - non-existent in nested path")
	fs.cd("/home")
	err = fs.cd("user1/nonexistent/projects")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		fmt.Println("Expected: Error: directory not found: nonexistent")
	}
	fmt.Printf("pwd: %s (should be unchanged)\n", fs.pwd())
	fmt.Println("Expected: /home\n")
}
