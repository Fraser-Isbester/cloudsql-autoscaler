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
})
