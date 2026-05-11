package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"gopkg.in/yaml.v3"
)

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error reading stdin:", err)
		os.Exit(1)
	}

	var v any
	if err := yaml.Unmarshal(data, &v); err != nil {
		fmt.Fprintln(os.Stderr, "Error parsing YAML:", err)
		os.Exit(1)
	}

	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error marshaling JSON:", err)
		os.Exit(1)
	}

	fmt.Println(string(out))
}
