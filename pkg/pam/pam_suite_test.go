/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package pam_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestPam(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "PAM Suite")
}
