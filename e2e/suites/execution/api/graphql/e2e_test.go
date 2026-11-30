//go:build e2e

package graphql

import (
	"testing"
	"time"

	"github.com/cyyber/qrl-tests/e2e/internal/live"
	"github.com/cyyber/qrl-tests/e2e/internal/testsuite"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
	"github.com/theQRL/go-qrl/core/types"
)

const specTimeout = ginkgo.SpecTimeout(time.Minute)

var (
	node    *live.Node
	url     string
	receipt *types.Receipt
)

func TestE2E(t *testing.T) {
	testsuite.Run(t, "GraphQL E2E suite")
}

var _ = ginkgo.BeforeSuite(func(ctx ginkgo.SpecContext) {
	node = testsuite.MustSucceed(testsuite.LoadRuntime().PrimaryNode(ctx))
	url = node.Participant.Execution.GraphQLURL
	gomega.Expect(url).NotTo(gomega.BeEmpty())

	_, _, receipt = testsuite.NewFundedWallet(ctx, node)
}, ginkgo.NodeTimeout(5*time.Minute))
