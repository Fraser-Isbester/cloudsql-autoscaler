package main

import (
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v3"
)

const manifestDir = "../../deploy/kubernetes/"

var _ = Describe("Kubernetes manifests", func() {
	It("ship the ConfigMap with dry run on", func() {
		raw, err := os.ReadFile(manifestDir + "configmap.yaml")
		Expect(err).NotTo(HaveOccurred())
		var cm struct {
			Data map[string]string `yaml:"data"`
		}
		Expect(yaml.Unmarshal(raw, &cm)).To(Succeed())
		Expect(cm.Data).To(HaveKeyWithValue("dry-run", "true"))
	})

	It("name only files that exist in the kustomization", func() {
		raw, err := os.ReadFile(manifestDir + "kustomization.yaml")
		Expect(err).NotTo(HaveOccurred())
		var k struct {
			Resources          []string `yaml:"resources"`
			ConfigMapGenerator []struct {
				Files []string `yaml:"files"`
			} `yaml:"configMapGenerator"`
		}
		Expect(yaml.Unmarshal(raw, &k)).To(Succeed())
		files := k.Resources
		for _, g := range k.ConfigMapGenerator {
			files = append(files, g.Files...)
		}
		Expect(files).NotTo(BeEmpty())
		for _, f := range files {
			Expect(manifestDir+f).To(BeAnExistingFile(), "kustomization.yaml names %s", f)
		}
	})
})
