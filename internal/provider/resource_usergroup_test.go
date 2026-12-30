// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"errors"
	"testing"

	"github.com/essent/terraform-provider-slack/internal/tb"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	tr "github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/slack-go/slack"
	"go.uber.org/mock/gomock"
)

func Test_Resource_UserGroup(t *testing.T) {
	testConfig(t, tr.TestStep{
		// arrange
		PreConfig: func() {
			ub := tb.NewUsergroupBuilder().WithName("<NAME>").WithHandle("<HANDLE>")
			ub.WithID("<ID>").WithDescription("<DESCRIPTION>")
			u := ub.Build()

			m := tb.MockSlackClient()
			m.EXPECT().CreateUserGroup(gomock.Any(), gomock.Any()).Return(*u, nil).AnyTimes()
			m.EXPECT().UpdateUserGroupMembers(gomock.Any(), gomock.Any(), gomock.Any()).Return(*u, nil).AnyTimes()
			m.EXPECT().GetUserGroups(gomock.Any(), gomock.Any()).Return([]slack.UserGroup{*u}, nil).AnyTimes()
			m.EXPECT().DisableUserGroup(gomock.Any(), gomock.Any()).Return(*u, nil).AnyTimes()
		},
		Config: `
			provider slack {
				slack_token = "<SLACK_TOKEN>"
			}
				
			resource "slack_usergroup" "group" {
				name = "<NAME>"
				handle = "<HANDLE>"
				description = "<DESCRIPTION>"
			}
		`,
		// assert
		Check: tr.ComposeTestCheckFunc(
			tr.TestCheckResourceAttrSet("slack_usergroup.group", "id"),
			tr.TestCheckResourceAttrSet("slack_usergroup.group", "name"),
			tr.TestCheckResourceAttrSet("slack_usergroup.group", "handle"),
			tr.TestCheckResourceAttrSet("slack_usergroup.group", "description"),

			tr.TestCheckResourceAttrWith("slack_usergroup.group", "id", tb.ExpectString("<ID>")),
			tr.TestCheckResourceAttrWith("slack_usergroup.group", "name", tb.ExpectString("<NAME>")),
			tr.TestCheckResourceAttrWith("slack_usergroup.group", "handle", tb.ExpectString("<HANDLE>")),
			tr.TestCheckResourceAttrWith("slack_usergroup.group", "description", tb.ExpectString("<DESCRIPTION>")),
		),
	})
}

func Test_Resource_UserGroup_KeepsSlackChannels_WhenChannelsNotConfigured(t *testing.T) {
	testConfig(t, tr.TestStep{
		// arrange
		PreConfig: func() {
			ub := tb.NewUsergroupBuilder().WithName("<NAME>").WithHandle("<HANDLE>")
			ub.WithID("<ID>").WithChannels([]string{"<CHANNEL_1>", "<CHANNEL_2>"})
			u := ub.Build()

			m := tb.MockSlackClient()
			m.EXPECT().CreateUserGroup(gomock.Any(), gomock.Any()).Return(*u, nil).AnyTimes()
			m.EXPECT().UpdateUserGroupMembers(gomock.Any(), gomock.Any(), gomock.Any()).Return(*u, nil).AnyTimes()
			m.EXPECT().GetUserGroups(gomock.Any(), gomock.Any()).Return([]slack.UserGroup{*u}, nil).AnyTimes()
			m.EXPECT().DisableUserGroup(gomock.Any(), gomock.Any()).Return(*u, nil).AnyTimes()
		},
		Config: `
			provider slack {
				slack_token = "<SLACK_TOKEN>"
			}

			resource "slack_usergroup" "group" {
				name = "<NAME>"
				handle = "<HANDLE>"
			}
		`,
		// assert
		Check: tr.ComposeTestCheckFunc(
			tr.TestCheckResourceAttrWith("slack_usergroup.group", "channels.#", tb.ExpectString("2")),
			tr.TestCheckResourceAttrWith("slack_usergroup.group", "channels.0", tb.ExpectString("<CHANNEL_1>")),
			tr.TestCheckResourceAttrWith("slack_usergroup.group", "channels.1", tb.ExpectString("<CHANNEL_2>")),
		),
	})
}

func Test_Resource_UserGroup_Error_WhenSlackClientNil(t *testing.T) {
	// arrange
	res := &resource.ConfigureResponse{}
	req := resource.ConfigureRequest{
		ProviderData: &SlackProviderData{
			Client: nil,
		},
	}

	test_instance := UserGroupResource{}

	// act
	test_instance.Configure(context.Background(), req, res)

	// assert
	if !res.Diagnostics.HasError() {
		t.Error("Expected diagnostics to have errors, but got none")
		return
	}
	if res.Diagnostics.Errors()[0].Summary() != "Invalid Provider Data" {
		t.Errorf("Expected error summary to be 'Invalid Provider Data', got: %s", res.Diagnostics.Errors()[0].Summary())
	}
}

func Test_Resource_UserGroup_Error_WhenSlackQueriesNil(t *testing.T) {
	// arrange
	tb.Init(t)
	defer tb.Finish()

	res := &resource.ConfigureResponse{}
	req := resource.ConfigureRequest{
		ProviderData: &SlackProviderData{
			Client: tb.MockSlackClient(),
		},
	}

	test_instance := UserGroupResource{}

	// act
	test_instance.Configure(context.Background(), req, res)

	// assert
	if !res.Diagnostics.HasError() {
		t.Error("Expected diagnostics to have errors, but got none")
		return
	}
	if res.Diagnostics.Errors()[0].Summary() != "Invalid Provider Data" {
		t.Errorf("Expected error summary to be 'Invalid Provider Data', got: %s", res.Diagnostics.Errors()[0].Summary())
	}
}

func Test_Resource_UserGroup_Read_KeepsState_WhenSlackCallFails(t *testing.T) {
	// arrange
	tb.Init(t)
	defer tb.Finish()

	m := tb.MockSlackClient()
	m.EXPECT().GetUserGroups(gomock.Any(), gomock.Any()).Return(nil, errors.New("slack server error: 503"))

	// act
	res := readUserGroup(t)

	// assert
	if !res.Diagnostics.HasError() {
		t.Error("Expected diagnostics to have errors, but got none")
	}
	if res.State.Raw.IsNull() {
		t.Error("Expected usergroup to stay in state, but it was removed")
	}
}

func Test_Resource_UserGroup_Read_RemovesFromState_WhenNotFound(t *testing.T) {
	// arrange
	tb.Init(t)
	defer tb.Finish()

	m := tb.MockSlackClient()
	m.EXPECT().GetUserGroups(gomock.Any(), gomock.Any()).Return([]slack.UserGroup{}, nil)

	// act
	res := readUserGroup(t)

	// assert
	if res.Diagnostics.HasError() {
		t.Errorf("Expected no errors, got: %v", res.Diagnostics)
	}
	if !res.State.Raw.IsNull() {
		t.Error("Expected usergroup to be removed from state, but it was kept")
	}
}

func readUserGroup(t *testing.T) *resource.ReadResponse {
	t.Helper()
	ctx := context.Background()
	r := &UserGroupResource{service: NewUserGroupService(tb.MockSlackClient())}

	schemaRes := &resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, schemaRes)

	state := tfsdk.State{Schema: schemaRes.Schema}
	model := NewUserGroupResourceModelBuilder().
		WithID("<ID>").
		WithName("<NAME>").
		WithHandle("<HANDLE>").
		WithChannels([]string{}).
		WithUsers([]string{}).
		Build()
	if diags := state.Set(ctx, model); diags.HasError() {
		t.Fatalf("Could not create state: %v", diags)
	}

	res := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, res)
	return res
}
