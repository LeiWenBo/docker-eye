//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"

	"github.com/docker/docker/client"
)

func main() {
	// Test 1: Default FromEnv
	fmt.Println("=== Test 1: client.FromEnv ===")
	cli1, err := client.NewClientWithOpts(client.FromEnv)
	if err != nil {
		fmt.Printf("Error with FromEnv: %v\n", err)
	} else {
		defer cli1.Close()
		v := cli1.ClientVersion()
		fmt.Printf("Client Version: %s\n", v)
		ctx := context.Background()
		info, err := cli1.Info(ctx)
		if err != nil {
			fmt.Printf("Error getting info: %v\n", err)
		} else {
			fmt.Printf("Connected! ServerVersion: %s\n", info.ServerVersion)
		}
	}

	// Test 2: WithAPIVersionNegotiation
	fmt.Println("\n=== Test 2: WithAPIVersionNegotiation ===")
	cli2, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		fmt.Printf("Error with WithAPIVersionNegotiation: %v\n", err)
	} else {
		defer cli2.Close()
		v := cli2.ClientVersion()
		fmt.Printf("Client Version: %s\n", v)
		ctx := context.Background()
		info, err := cli2.Info(ctx)
		if err != nil {
			fmt.Printf("Error getting info: %v\n", err)
		} else {
			fmt.Printf("Connected! ServerVersion: %s\n", info.ServerVersion)
		}
	}
}
