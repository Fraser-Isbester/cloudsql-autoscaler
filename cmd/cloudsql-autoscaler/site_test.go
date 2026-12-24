package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/prometheus/client_golang/prometheus"
	sqladmin "google.golang.org/api/sqladmin/v1"

	"github.com/fraser-isbester/cloudsql-autoscaler/internal/fakegcp"
	"github.com/fraser-isbester/cloudsql-autoscaler/pkg/analyzer"
	"github.com/fraser-isbester/cloudsql-autoscaler/pkg/cloudsql"
	"github.com/fraser-isbester/cloudsql-autoscaler/pkg/config"
	"github.com/fraser-isbester/cloudsql-autoscaler/pkg/daemon"
)

// The website shows what the tool really prints and the tables it really uses.
// These specs fail when the site is out of date; `make site-docs` rewrites it.
var updateSite = flag.Bool("update-site", false, "rewrite the generated parts of site/")

const siteDir = "../../site/src/"

// expectSite compares a whole generated file.
func expectSite(path, want string) {
	GinkgoHelper()
	if *updateSite {
		Expect(os.WriteFile(siteDir+path, []byte(want), 0o644)).To(Succeed())
	}
	got, err := os.ReadFile(siteDir + path)
	Expect(err).NotTo(HaveOccurred())
	Expect(string(got)).To(Equal(want), "site/src/%s is out of date: run make site-docs", path)
}

// expectSiteBlock compares the part of a page between its generated markers.
func expectSiteBlock(page, name, want string) {
	GinkgoHelper()
	raw, err := os.ReadFile(siteDir + page)
	Expect(err).NotTo(HaveOccurred())
	begin, end := fmt.Sprintf("<!-- generated: %s -->\n", name), "<!-- end generated -->"
	head, rest, ok := strings.Cut(string(raw), begin)
	Expect(ok).To(BeTrue(), "%s has no %q marker", page, name)
	_, tail, ok := strings.Cut(rest, end)
	Expect(ok).To(BeTrue(), "%s: %q is not closed", page, name)
	expectSite(page, head+begin+"\n"+want+"\n"+end+tail)
}

func captureStdout(run func()) string {
	GinkgoHelper()
	prev := os.Stdout
	r, w, err := os.Pipe()
	Expect(err).NotTo(HaveOccurred())
	os.Stdout = w
	out := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		out <- string(b)
	}()
	func() {
		defer func() { os.Stdout = prev; _ = w.Close() }()
		run()
	}()
	return <-out
}

// exampleFleet is the project the site's examples analyze.
func exampleFleet(cfg *config.Config) *analyzer.ProjectAnalyzer {
	GinkgoHelper()
	ctx := context.Background()
	sql := fakegcp.NewSQLAdmin()
	DeferCleanup(sql.Close)
	mon, err := fakegcp.NewMonitoring()
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(mon.Close)

	n := int(cfg.MetricsPeriod / cfg.MetricsInterval)
	now := time.Now().Truncate(cfg.MetricsInterval)
	for _, db := range []struct {
		name, tier, edition string
		cpu, mem            float64
	}{
		{"orders", "db-perf-optimized-N-4", "ENTERPRISE_PLUS", 0.914, 0.683},
		{"sessions", "db-perf-optimized-N-8", "ENTERPRISE_PLUS", 0.121, 0.274},
		{"billing", "db-custom-8-32768", "ENTERPRISE", 0.187, 0.312},
		{"search", "db-perf-optimized-N-8", "ENTERPRISE_PLUS", 0.622, 0.588},
	} {
		sql.AddInstance(&sqladmin.DatabaseInstance{
			Name: db.name, State: "RUNNABLE", Region: "us-central1",
			Settings: &sqladmin.Settings{Tier: db.tier, Edition: db.edition},
		})
		mon.SetInstanceSeries(db.name, fakegcp.MetricCPU, fakegcp.Constant(now, cfg.MetricsInterval, n, db.cpu))
		mon.SetInstanceSeries(db.name, fakegcp.MetricMemory, fakegcp.Constant(now, cfg.MetricsInterval, n, db.mem))
	}
	sc, err := cloudsql.NewClient(ctx, cfg.ProjectID, sql.ClientOptions()...)
	Expect(err).NotTo(HaveOccurred())
	mc, err := cloudsql.NewMetricsClient(ctx, cfg.ProjectID, mon.ClientOptions()...)
	Expect(err).NotTo(HaveOccurred())
	pa := analyzer.NewProjectAnalyzerFromClients(cfg, sc, mc)
	DeferCleanup(pa.Close)
	return pa
}

var _ = Describe("Website", func() {
	exampleRun := func(format string) string {
		GinkgoHelper()
		DeferCleanup(func(p, o string) { projectID, output = p, o }, projectID, output)
		projectID, output = "acme-prod", format
		pa := exampleFleet(configFromFlags())
		return captureStdout(func() { Expect(analyzeAllInstances(context.Background(), pa)).To(Succeed()) })
	}

	It("shows the table a dry run prints", func() {
		out := exampleRun("table")
		expectSite("examples/table.txt", out[strings.Index(out, "| Instance"):])
	})

	It("shows the JSON a dry run prints", func() {
		out := exampleRun("json")
		out = regexp.MustCompile(`"timestamp": "[^"]+"`).ReplaceAllString(out[strings.Index(out, "{\n"):], `"timestamp": "2026-12-24T09:00:00Z"`)
		expectSiteBlock("content/docs/cli.md", "json", "```json\n"+strings.TrimSpace(out)+"\n```\n")
	})

	It("has the current --help", func() {
		page, err := os.ReadFile(siteDir + "content/docs/cli.md")
		Expect(err).NotTo(HaveOccurred())
		// Cobra adds the help flag when it runs; the spec does not run the command.
		rootCmd.InitDefaultHelpFlag()
		help := regexp.MustCompile(`(?m)[ \t]+$`).ReplaceAllString(rootCmd.Long+"\n\n"+rootCmd.UsageString(), "")
		Expect(string(page)).To(ContainSubstring(strings.TrimSpace(help)), "cli.md is out of date: run make site-docs")
	})

	It("lists the profiles", func() {
		var b strings.Builder
		b.WriteString("| Profile | Scales up above | Scales down below | Looks back |\n| --- | --- | --- | --- |\n")
		for _, p := range []string{"default", "conservative", "aggressive"} {
			c := buildConfigFromProfile(p)
			fmt.Fprintf(&b, "| `%s` | %.0f%% | %.0f%% | %.0f days |\n", p, c.ScaleUpThreshold*100, c.ScaleDownThreshold*100, c.MetricsPeriod.Hours()/24)
		}
		expectSiteBlock("content/docs/decisions.md", "profiles", b.String())
	})

	It("lists the machine types", func() {
		ladders := map[string][]config.MachineType{}
		for _, mt := range config.MachineTypeRegistry {
			family := "db-" + mt.Series + "-" + mt.Tier
			ladders[family] = append(ladders[family], mt)
		}
		for name := "db-perf-optimized-N-2"; ; {
			mt, err := config.GetMachineType(name)
			Expect(err).NotTo(HaveOccurred())
			ladders["db-perf-optimized-N"] = append(ladders["db-perf-optimized-N"], mt)
			if name, err = config.GetNextLargerMachineType(name); err != nil {
				break
			}
		}
		families := make([]string, 0, len(ladders))
		for f := range ladders {
			families = append(families, f)
		}
		slices.Sort(families)
		var b strings.Builder
		b.WriteString("| Family | Sizes, as vCPUs / GB of memory |\n| --- | --- |\n")
		for _, f := range families {
			slices.SortFunc(ladders[f], func(a, b config.MachineType) int { return a.CPU - b.CPU })
			var sizes []string
			for _, mt := range ladders[f] {
				sizes = append(sizes, fmt.Sprintf("%d / %g", mt.CPU, mt.MemoryGB))
			}
			fmt.Fprintf(&b, "| `%s` | %s |\n", f, strings.Join(sizes, " → "))
		}
		expectSiteBlock("content/docs/machine-types.md", "types", b.String())
	})

	It("lists the metrics a cycle exports", func() {
		cfg := config.DefaultConfig()
		cfg.ProjectID = "acme-prod"
		daemon.InitMetrics()
		// billing needs downtime and there is no --force, so this covers a failure too.
		runner := daemon.NewAutoscalingRunner(exampleFleet(cfg), daemon.NewDaemonConfig(cfg, time.Minute, 8080, true), daemon.NewPrometheusMetricsReporter())
		captureStdout(func() { Expect(runner.RunCycle(context.Background())).NotTo(Succeed()) })

		families, err := prometheus.DefaultGatherer.Gather()
		Expect(err).NotTo(HaveOccurred())
		var b strings.Builder
		b.WriteString("| Metric | Type | Meaning |\n| --- | --- | --- |\n")
		for _, f := range families {
			name, ours := strings.CutPrefix(f.GetName(), "cloudsql_autoscaler_")
			if !ours {
				continue
			}
			var labels []string
			for _, l := range f.GetMetric()[0].GetLabel() {
				labels = append(labels, l.GetName())
			}
			if labels != nil {
				name += "{" + strings.Join(labels, ", ") + "}"
			}
			fmt.Fprintf(&b, "| `%s` | %s | %s |\n", name, strings.ToLower(f.GetType().String()), f.GetHelp())
		}
		expectSiteBlock("content/docs/daemon.md", "metrics", b.String())
	})
})
