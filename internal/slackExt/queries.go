// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package slackExt

import (
	"context"
	"fmt"

	"github.com/slack-go/slack"
)

type Queries interface {
	FindUserGroupByField(ctx context.Context, field, value string, includeDisabled bool) (slack.UserGroup, error)
}

type UserGroupNotFoundError struct {
	Field string
	Value string
}

func (e *UserGroupNotFoundError) Error() string {
	return fmt.Sprintf("no usergroup with %s %q found", e.Field, e.Value)
}

func NewQueries(client Client) Queries {
	return &queriesImpl{client}
}
