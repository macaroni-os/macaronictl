/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package portage_test

import (
	"testing"

	"github.com/macaroni-os/macaronictl/pkg/logger"
	"github.com/macaroni-os/macaronictl/pkg/specs"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestPortage(t *testing.T) {
	RegisterFailHandler(Fail)
	logger.NewMacaroniCtlLogger(specs.NewMacaroniCtlConfig(nil)).SetAsDefault()
	RunSpecs(t, "Portage Suite")
}
