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

package api

// GetOciAlOs gets a single OciAlOs integration matching the
// provided integration guid
func (svc *CloudAccountsService) GetOciAlOs(guid string) (
	response OciAlOsIntegrationResponse,
	err error,
) {
	err = svc.get(guid, &response)
	return
}

// UpdateOciAlOs updates a single OciAlOs integration on the Lacework Server
func (svc *CloudAccountsService) UpdateOciAlOs(data CloudAccount) (
	response OciAlOsIntegrationResponse,
	err error,
) {
	err = svc.update(data.ID(), data, &response)
	return
}

type OciAlOsIntegrationResponse struct {
	Data OciAlOs `json:"data"`
}

// OciAlOs is an OCI audit log integration: the tenancy's audit log, delivered to
// Object Storage by the resources of the Lacework OCI audit log Terraform module.
// One integration covers every region of a tenancy.
type OciAlOs struct {
	v2CommonIntegrationData
	Data OciAlOsData `json:"data"`
}

// OciAlOsData carries the OciCfg credential fields, plus the two values that
// locate the audit resources in every region: the compartment that holds them
// and the name the bucket, stream and connector share
// (lacework-oci-audit-<suffix>, the module's resource_name output).
type OciAlOsData struct {
	Credentials   OciAlOsCredentials `json:"credentials"`
	HomeRegion    string             `json:"homeRegion"`
	TenantID      string             `json:"tenantId"`
	TenantName    string             `json:"tenantName"`
	UserOCID      string             `json:"userOcid"`
	CompartmentID string             `json:"compartmentId"`
	ResourceName  string             `json:"resourceName"`
}

type OciAlOsCredentials struct {
	Fingerprint string `json:"fingerprint"`
	PrivateKey  string `json:"privateKey,omitempty"`
}
