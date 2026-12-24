package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	sqladmin "google.golang.org/api/sqladmin/v1"

	"github.com/fraser-isbester/cloudsql-autoscaler/internal/fakegcp"
	"github.com/fraser-isbester/cloudsql-autoscaler/pkg/analyzer"
	"github.com/fraser-isbester/cloudsql-autoscaler/pkg/cloudsql"
	"github.com/fraser-isbester/cloudsql-autoscaler/pkg/config"
)

// captureOutput returns what run writes to stdout and to stderr.
func captureOutput(run func()) (stdout, stderr string) {
	GinkgoHelper()
	prev := os.Stderr
	r, w, err := os.Pipe()
	Expect(err).NotTo(HaveOccurred())
	os.Stderr = w
	out := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		out <- string(b)
	}()
	func() {
		defer func() { os.Stderr = prev; _ = w.Close() }()
		stdout = captureStdout(run)
	}()
	return stdout, <-out
}

var _ = Describe("--output json", func() {
	var cfg *config.Config

	BeforeEach(func() {
		DeferCleanup(func(o, p string, d bool) { output, projectID, dryRun = o, p, d }, output, projectID, dryRun)
		output, projectID = "json", "test-project"
		cfg = config.DefaultConfig()
		cfg.ProjectID = projectID
	})

	expectJSON := func(stdout string) {
		GinkgoHelper()
		var summary OutputSummary
		Expect(json.Unmarshal([]byte(stdout), &summary)).To(Succeed(), "stdout is not JSON:\n%s", stdout)
		Expect(summary.ScalingResults).NotTo(BeEmpty())
	}

	for _, dry := range []bool{true, false} {
		It(fmt.Sprintf("prints only JSON to stdout for the whole project (dry run %t)", dry), func() {
			dryRun, cfg.DryRun = dry, dry
			stdout, stderr := captureOutput(func() { _ = analyzeAllInstances(context.Background(), fakeFleet(cfg)) })
			expectJSON(stdout)
			Expect(stderr).To(ContainSubstring("Analyzing instance: orders"))
			if !dry {
				Expect(stderr).To(ContainSubstring("Successfully scaled instance orders"))
			}
		})

		It(fmt.Sprintf("prints only JSON to stdout for named instances (dry run %t)", dry), func() {
			dryRun, cfg.DryRun = dry, dry
			stdout, stderr := captureOutput(func() {
				_ = analyzeSpecificInstances(context.Background(), fakeFleet(cfg), []string{"orders", "billing"})
			})
			expectJSON(stdout)
			Expect(stderr).To(ContainSubstring("Fetching instance information for orders"))
			if !dry {
				Expect(stderr).To(ContainSubstring("Successfully scaled instance orders"))
			}
		})
	}

	It("keeps the warning for an unreadable instance off stdout", func() {
		ctx := context.Background()
		sql := fakegcp.NewSQLAdmin()
		DeferCleanup(sql.Close)
		mon, err := fakegcp.NewMonitoring()
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(mon.Close)
		for _, name := range []string{"db1", "db2"} {
			sql.AddInstance(&sqladmin.DatabaseInstance{
				Name: name, State: "RUNNABLE", Region: "us-central1",
				Settings: &sqladmin.Settings{Tier: "db-custom-2-8192", Edition: "ENTERPRISE"},
			})
		}
		sql.FailWith("GET", "/instances/db2", http.StatusForbidden)
		sc, err := cloudsql.NewClient(ctx, cfg.ProjectID, sql.ClientOptions()...)
		Expect(err).NotTo(HaveOccurred())
		mc, err := cloudsql.NewMetricsClient(ctx, cfg.ProjectID, mon.ClientOptions()...)
		Expect(err).NotTo(HaveOccurred())
		pa := analyzer.NewProjectAnalyzerFromClients(cfg, sc, mc)
		DeferCleanup(pa.Close)

		stdout, stderr := captureOutput(func() { _ = analyzeAllInstances(ctx, pa) })
		expectJSON(stdout)
		Expect(stderr).To(ContainSubstring("Warning: failed to get details for instance db2"))
	})
})
