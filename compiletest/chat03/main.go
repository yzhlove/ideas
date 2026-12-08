package main

import (
	"context"
	"fmt"
	"log"
	"net/netip"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
)

func main() {

	cc, err := client.New(client.FromEnv, client.WithUserAgent("docker-test/1.0.0"))
	if err != nil {
		log.Fatal(err)
	}
	defer cc.Close()

	dockerImage := "docker.io/library/nginx:stable-alpine"
	fmt.Println("---------0")
	resp, err := cc.ImagePull(context.Background(), dockerImage, client.ImagePullOptions{
		All:           false,
		RegistryAuth:  "",
		PrivilegeFunc: nil,
		Platforms:     nil,
	})

	if err != nil {
		log.Fatal(err)
	}

	for msg, err := range resp.JSONMessages(context.Background()) {
		if err != nil {
			log.Fatal(err)
		} else {
			fmt.Printf("msg: ID:%#v  Stream:%#v  Status:%#v  Error:%#v\n", msg.ID, msg.Stream, msg.Status, msg.Error)
		}
	}

	port := network.MustParsePort("80/tcp")
	bindport := network.PortBinding{
		HostIP:   netip.MustParseAddr("127.0.0.1"),
		HostPort: "7788",
	}

	created, err := cc.ContainerCreate(context.Background(), client.ContainerCreateOptions{
		HostConfig: &container.HostConfig{
			PortBindings: network.PortMap{port: {bindport}},
		},
		Name:  "TestNginx",
		Image: dockerImage,
	})
	if err != nil {
		log.Fatal(err)
	}

	_, err = cc.ContainerStart(context.Background(), created.ID, client.ContainerStartOptions{})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Ok.")
}
