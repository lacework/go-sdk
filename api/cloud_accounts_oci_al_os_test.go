//
// Copyright:: Copyright 2026, Lacework Inc.
// License:: Apache License, Version 2.0
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package api_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/lacework/go-sdk/v2/api"
	"github.com/lacework/go-sdk/v2/internal/intgguid"
	"github.com/lacework/go-sdk/v2/internal/lacework"
	"github.com/stretchr/testify/assert"
)

func TestCloudAccountsOciAlOsType(t *testing.T) {
	assert.Equal(t, "OciAlOs", api.OciAlOsCloudAccount.String())
	caType, found := api.FindCloudAccountType("OciAlOs")
	assert.True(t, found)
	assert.Equal(t, api.OciAlOsCloudAccount, caType)
}

func TestCloudAccountsOciAlOsCreate(t *testing.T) {
	var (
		intgGUID   = intgguid.New()
		fakeServer = lacework.MockServer()
	)
	fakeServer.MockToken("TOKEN")
	defer fakeServer.Close()

	fakeServer.MockAPI("CloudAccounts", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method, "Create() should be a POST method")

		if assert.NotNil(t, r.Body) {
			body := httpBodySniffer(r)
			assert.Contains(t, body, "\"type\":\"OciAlOs\"", "wrong cloud account type")
			assert.Contains(t, body, "\"compartmentId\":\"ocid1.compartment.oc1..abcdefghijklmnopqrstuvwxyz\"",
				"wrong compartment ID")
			assert.Contains(t, body, "\"resourceName\":\"lacework-oci-audit-a1b2c3\"", "wrong resource name")
			assert.Contains(t, body, "\"privateKey\":\"-----BEGIN PRIVATE KEY-----", "private key missing")
		}

		fmt.Fprint(w, generateCloudAccountResponse(singleOciAlOsCloudAccount(intgGUID)))
	})

	c, err := api.NewClient("test",
		api.WithToken("TOKEN"),
		api.WithURL(fakeServer.URL()),
	)
	assert.Nil(t, err)

	data := ociAlOsData()
	data.Credentials.PrivateKey = "-----BEGIN PRIVATE KEY-----\n...\n-----END PRIVATE KEY-----\n"
	response, err := c.V2.CloudAccounts.Create(
		api.NewCloudAccount("integration_name", api.OciAlOsCloudAccount, data),
	)
	assert.Nil(t, err)
	assert.Equal(t, intgGUID, response.Data.IntgGuid)
	assert.Equal(t, "OciAlOs", response.Data.Type)
}

func TestCloudAccountsOciAlOsGet(t *testing.T) {
	var (
		intgGUID   = intgguid.New()
		apiPath    = fmt.Sprintf("CloudAccounts/%s", intgGUID)
		fakeServer = lacework.MockServer()
	)
	fakeServer.MockToken("TOKEN")
	defer fakeServer.Close()

	fakeServer.MockAPI(apiPath, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method, "GetOciAlOs() should be a GET method")
		fmt.Fprint(w, generateCloudAccountResponse(singleOciAlOsCloudAccount(intgGUID)))
	})

	c, err := api.NewClient("test",
		api.WithToken("TOKEN"),
		api.WithURL(fakeServer.URL()),
	)
	assert.Nil(t, err)

	response, err := c.V2.CloudAccounts.GetOciAlOs(intgGUID)
	assert.Nil(t, err)
	assert.Equal(t, intgGUID, response.Data.IntgGuid)
	assertOciAlOsResponseMatches(t, response)
}

func TestCloudAccountsOciAlOsUpdate(t *testing.T) {
	var (
		intgGUID   = intgguid.New()
		apiPath    = fmt.Sprintf("CloudAccounts/%s", intgGUID)
		fakeServer = lacework.MockServer()
	)
	fakeServer.MockToken("TOKEN")
	defer fakeServer.Close()

	fakeServer.MockAPI(apiPath, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "PATCH", r.Method, "UpdateOciAlOs() should be a PATCH method")

		if assert.NotNil(t, r.Body) {
			body := httpBodySniffer(r)
			assert.Contains(t, body, intgGUID, "INTG_GUID missing")
			assert.Contains(t, body, "integration_name", "cloud account name is missing")
			assert.Contains(t, body, "OciAlOs", "wrong cloud account type")
			assert.Contains(t, body, "enabled\":1", "cloud account is not enabled")
			assert.Contains(t, body, "us-sanjose-1", "wrong home region")
			assert.Contains(t, body, "ocid1.tenancy.oc1..abcdefghijklmnopqrstuvwxyz", "wrong tenant ID")
			assert.Contains(t, body, "integration_tenant", "wrong tenant name")
			assert.Contains(t, body, "ocid1.user.oc1..abcdefghijklmnopqrstuvwxyz", "wrong user OCID")
			assert.Contains(t, body, "ocid1.compartment.oc1..abcdefghijklmnopqrstuvwxyz", "wrong compartment ID")
			assert.Contains(t, body, "lacework-oci-audit-a1b2c3", "wrong resource name")
			assert.Contains(t, body, "01:02:03:04:05:06:07:08:09:0A:0B:0C:0D:0E:0F", "wrong fingerprint")
			assert.NotContains(t, body, "privateKey", "an empty private key should be omitted")
		}

		fmt.Fprint(w, generateCloudAccountResponse(singleOciAlOsCloudAccount(intgGUID)))
	})

	c, err := api.NewClient("test",
		api.WithToken("TOKEN"),
		api.WithURL(fakeServer.URL()),
	)
	assert.Nil(t, err)

	cloudAccount := api.NewCloudAccount("integration_name", api.OciAlOsCloudAccount, ociAlOsData())
	assert.Equal(t, "integration_name", cloudAccount.Name, "OciAlOs cloud account name mismatch")
	assert.Equal(t, "OciAlOs", cloudAccount.Type, "a new OciAlOs cloud account should match its type")
	assert.Equal(t, 1, cloudAccount.Enabled, "a new OciAlOs cloud account should be enabled")
	cloudAccount.IntgGuid = intgGUID

	response, err := c.V2.CloudAccounts.UpdateOciAlOs(cloudAccount)
	assert.Nil(t, err)
	assert.Equal(t, intgGUID, response.Data.IntgGuid)
	assertOciAlOsResponseMatches(t, response)
}

func ociAlOsData() api.OciAlOsData {
	return api.OciAlOsData{
		Credentials: api.OciAlOsCredentials{
			Fingerprint: "01:02:03:04:05:06:07:08:09:0A:0B:0C:0D:0E:0F",
		},
		HomeRegion:    "us-sanjose-1",
		TenantID:      "ocid1.tenancy.oc1..abcdefghijklmnopqrstuvwxyz",
		TenantName:    "integration_tenant",
		UserOCID:      "ocid1.user.oc1..abcdefghijklmnopqrstuvwxyz",
		CompartmentID: "ocid1.compartment.oc1..abcdefghijklmnopqrstuvwxyz",
		ResourceName:  "lacework-oci-audit-a1b2c3",
	}
}

func assertOciAlOsResponseMatches(t *testing.T, response api.OciAlOsIntegrationResponse) {
	assert.Equal(t, "integration_name", response.Data.Name)
	assert.Equal(t, "OciAlOs", response.Data.Type)
	assert.True(t, response.Data.State.Ok)
	assert.Equal(t, ociAlOsData(), response.Data.Data)
}

func singleOciAlOsCloudAccount(id string) string {
	return `{
		"createdOrUpdatedBy": "test@lacework.net",
		"createdOrUpdatedTime": "2026-12-02T09:45:37.766Z",
		"enabled": 1,
		"intgGuid": "` + id + `",
		"isOrg": 0,
		"name": "integration_name",
		"state": {
			"ok": true,
			"lastUpdatedTime": 1764668737766,
			"lastSuccessfulTime": 1764668737766,
			"details": {}
		},
		"type": "OciAlOs",
		"data": {
			"homeRegion": "us-sanjose-1",
			"tenantId": "ocid1.tenancy.oc1..abcdefghijklmnopqrstuvwxyz",
			"tenantName": "integration_tenant",
			"userOcid": "ocid1.user.oc1..abcdefghijklmnopqrstuvwxyz",
			"compartmentId": "ocid1.compartment.oc1..abcdefghijklmnopqrstuvwxyz",
			"resourceName": "lacework-oci-audit-a1b2c3",
			"credentials": {
				"fingerprint": "01:02:03:04:05:06:07:08:09:0A:0B:0C:0D:0E:0F"
			}
		}
	}`
}
