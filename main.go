package main

import (
	"archive/tar"
	"archive/zip"
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/moby/moby/client"
)

func main() {

	imageName := "python-app:latest"
	runtime := flag.String("runtime", "", "runtime to use (node | python)")
	flag.Parse()

	if *runtime == "" {
		panic("runtime must be provided")
	}

	userZip, err := zip.OpenReader("add.zip")
	if err != nil {
		panic(err)
	}
	defer userZip.Close()

	ctx := context.Background()

	buildContext := zipToTarWithDockerfile(&userZip.Reader, *runtime)

	cli, err := client.New(client.FromEnv)
	if err != nil {
		panic(err)
	}
	defer cli.Close()

	image, err := cli.ImageBuild(ctx, buildContext, client.ImageBuildOptions{
		Tags:       []string{imageName},
		Dockerfile: "Dockerfile",
		Remove:     true,
	})
	if err != nil {
		panic(err)
	}

	io.Copy(os.Stdout, image.Body)

	fmt.Println("Build completed")
}

func zipToTarWithDockerfile(zr *zip.Reader, runtime string) io.Reader {
	pr, pw := io.Pipe()

	go func() {
		defer pw.Close()

		tw := tar.NewWriter(pw)
		defer tw.Close()

		for _, file := range zr.File {

			rc, err := file.Open()
			if err != nil {
				pw.CloseWithError(err)
				return
			}

			header := &tar.Header{
				Name: file.Name,
				Mode: 0644,
				Size: int64(file.UncompressedSize64),
			}

			if err := tw.WriteHeader(header); err != nil {
				rc.Close()
				pw.CloseWithError(err)
				return
			}

			if _, err := io.Copy(tw, rc); err != nil {
				rc.Close()
				pw.CloseWithError(err)
				return
			}

			rc.Close()
		}

		var dockerfile string

		switch runtime {
		case "node":
			dockerfile = "FROM localhost:5000/runtimes/node:1.0\nCOPY . /function\n"
		case "python":
			dockerfile = "FROM localhost:5000/runtimes/python:1.0\nCOPY . /function\n"
		default:
			pw.CloseWithError(fmt.Errorf("unsupported runtime"))
			return
		}

		dfBytes := []byte(dockerfile)

		header := &tar.Header{
			Name: "Dockerfile",
			Mode: 0644,
			Size: int64(len(dfBytes)),
		}

		if err := tw.WriteHeader(header); err != nil {
			pw.CloseWithError(err)
			return
		}

		if _, err := tw.Write(dfBytes); err != nil {
			pw.CloseWithError(err)
			return
		}
	}()

	return pr
}
