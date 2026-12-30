// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dependencies

import (
	"github.com/essent/terraform-provider-slack/internal/slackExt"
	"github.com/slack-go/slack"
)

type Dependencies interface {
	CreateSlackClient(token string) slackExt.Client
	CreateSlackQueries(client slackExt.Client) slackExt.Queries
}

type dependenciesImpl struct {
}

func (d *dependenciesImpl) CreateSlackClient(token string) slackExt.Client {
	retry := slack.DefaultRetryConfig()
	retry.Handlers = []slack.RetryHandler{
		slack.NewConnectionErrorRetryHandler(),
		slack.NewServerErrorRetryHandler(retry),
	}
	return slackExt.New(slack.New(token, slack.OptionRetryConfig(retry)))
}

func (d *dependenciesImpl) CreateSlackQueries(client slackExt.Client) slackExt.Queries {
	return slackExt.NewQueries(client)
}

func New() Dependencies {
	return &dependenciesImpl{}
}
