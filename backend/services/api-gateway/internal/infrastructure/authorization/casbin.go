package authorization

import (
	"embed"
	"encoding/csv"
	"fmt"
	"io"
	"strings"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
)

//go:embed model.conf policy.csv
var configuration embed.FS

// Authorizer evaluates RBAC policies using a concurrency-safe Casbin enforcer.
type Authorizer struct {
	enforcer *casbin.SyncedEnforcer
}

func New() (*Authorizer, error) {
	modelContents, err := configuration.ReadFile("model.conf")
	if err != nil {
		return nil, fmt.Errorf("read Casbin model: %w", err)
	}
	policyContents, err := configuration.ReadFile("policy.csv")
	if err != nil {
		return nil, fmt.Errorf("read Casbin policy: %w", err)
	}

	accessModel, err := model.NewModelFromString(string(modelContents))
	if err != nil {
		return nil, fmt.Errorf("parse Casbin model: %w", err)
	}
	enforcer, err := casbin.NewSyncedEnforcer(accessModel)
	if err != nil {
		return nil, fmt.Errorf("create Casbin enforcer: %w", err)
	}

	if err := loadPolicy(enforcer, string(policyContents)); err != nil {
		return nil, err
	}
	return &Authorizer{enforcer: enforcer}, nil
}

func (a *Authorizer) Enforce(subject, object, action string) (bool, error) {
	return a.enforcer.Enforce(subject, object, action)
}

func loadPolicy(enforcer *casbin.SyncedEnforcer, contents string) error {
	reader := csv.NewReader(strings.NewReader(contents))
	reader.Comment = '#'
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1

	for line := 1; ; line++ {
		record, err := reader.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read Casbin policy line %d: %w", line, err)
		}
		if len(record) == 0 || strings.TrimSpace(strings.Join(record, "")) == "" {
			continue
		}

		var added bool
		switch {
		case len(record) == 4 && strings.TrimSpace(record[0]) == "p":
			added, err = enforcer.AddPolicy(strings.TrimSpace(record[1]), strings.TrimSpace(record[2]), strings.TrimSpace(record[3]))
		case len(record) == 3 && strings.TrimSpace(record[0]) == "g":
			added, err = enforcer.AddGroupingPolicy(strings.TrimSpace(record[1]), strings.TrimSpace(record[2]))
		default:
			return fmt.Errorf("invalid Casbin policy on line %d", line)
		}
		if err != nil {
			return fmt.Errorf("load Casbin policy line %d: %w", line, err)
		}
		if !added {
			return fmt.Errorf("duplicate Casbin policy on line %d", line)
		}
	}
}
