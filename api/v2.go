//
// Author:: Salim Afiune Maya (<afiune@lacework.net>)
// Copyright:: Copyright 2021, Lacework Inc.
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

import (
	"fmt"
	"net/url"

	"github.com/pkg/errors"
	"go.uber.org/zap"
)

// V2Endpoints groups all APIv2 endpoints available, they are grouped by
// schema which matches with our service architecture
type V2Endpoints struct {
	client *Client

	// Every schema must have its own service
	UserProfile               *UserProfileService
	AlertChannels             *AlertChannelsService
	Alert                     *v2alertProfilesService
	AlertRules                *AlertRulesService
	ReportRules               *ReportRulesService
	CloudAccounts             *CloudAccountsService
	Components                *ComponentsService
	ComponentData             *ComponentDataService
	ContainerRegistries       *ContainerRegistriesService
	Configs                   *v2ConfigService
	FeatureFlags              *FeatureFlagsService
	Frameworks                *FrameworksService
	ResourceGroups            *ResourceGroupsService
	AgentAccessTokens         *AgentAccessTokensService
	AgentInfo                 *AgentInfoService
	Inventory                 *InventoryService
	ComplianceEvaluations     *ComplianceEvaluationService
	Query                     *QueryService
	OrganizationInfo          *OrganizationInfoService
	Policy                    *PolicyService
	Reports                   *ReportsService
	ReportDefinitions         *ReportDefinitionsService
	Metrics                   *MetricsService
	ReportDistributions       *ReportDistributionsService
	Entities                  *EntitiesService
	Schemas                   *SchemasService
	Datasources               *DatasourcesService
	DataExportRules           *DataExportRulesService
	TeamMembers               *TeamMembersService
	VulnerabilityExceptions   *VulnerabilityExceptionsService
	Vulnerabilities           *v2VulnerabilitiesService
	VulnerabilityObservations *v2VulnerabilityObservationsService
	Alerts                    *AlertsService
	Suppressions              *SuppressionsServiceV2
	Recommendations           *RecommendationsServiceV2
}

func NewV2Endpoints(c *Client) *V2Endpoints {
	v2 := &V2Endpoints{c,
		&UserProfileService{c},
		&AlertChannelsService{c},
		NewV2AlertProfilesService(c),
		&AlertRulesService{c},
		&ReportRulesService{c},
		&CloudAccountsService{c},
		&ComponentsService{c},
		&ComponentDataService{c},
		&ContainerRegistriesService{c},
		NewV2ConfigService(c),
		&FeatureFlagsService{c},
		&FrameworksService{c},
		&ResourceGroupsService{c},
		&AgentAccessTokensService{c},
		&AgentInfoService{c},
		&InventoryService{c},
		&ComplianceEvaluationService{c},
		&QueryService{c},
		&OrganizationInfoService{c},
		NewV2PolicyService(c),
		NewReportsService(c),
		&ReportDefinitionsService{c},
		&MetricsService{c},
		&ReportDistributionsService{c},
		&EntitiesService{c},
		&SchemasService{c, map[integrationSchema]V2Service{}},
		&DatasourcesService{c},
		&DataExportRulesService{c},
		&TeamMembersService{c},
		&VulnerabilityExceptionsService{c},
		NewV2VulnerabilitiesService(c),
		NewV2VulnerabilityObservationsService(c),
		&AlertsService{c},
		&SuppressionsServiceV2{c,
			&AwsSuppressionsV2{c},
			&AzureSuppressionsV2{c},
			&GcpSuppressionsV2{c},
		},
		&RecommendationsServiceV2{c,
			&AwsRecommendationsV2{c},
			&AzureRecommendationsV2{c},
			&GcpRecommendationsV2{c},
		},
	}

	v2.Schemas.Services = map[integrationSchema]V2Service{
		AlertChannels:           &AlertChannelsService{c},
		AlertRules:              &AlertRulesService{c},
		CloudAccounts:           &CloudAccountsService{c},
		ContainerRegistries:     &ContainerRegistriesService{c},
		ResourceGroups:          &ResourceGroupsService{c},
		TeamMembers:             &TeamMembersService{c},
		ReportRules:             &ReportRulesService{c},
		VulnerabilityExceptions: &VulnerabilityExceptionsService{c},
	}
	return v2
}

type V2Service interface {
	Get(string, interface{}) error
	Delete(string) error
}

type V2CommonIntegration struct {
	Data v2CommonIntegrationData `json:"data"`
}

// V2RawType is the interface that should be implemented when
// a struct is a response that contains v2CommonIntegrationData.
// This include AlertChannelRaw, CloudAccountRaw, ContainerRegistryRaw
type V2RawType interface {
	GetData() any
	GetCommon() v2CommonIntegrationData
}

type V2Pagination struct {
	Rows      int `json:"rows"`
	TotalRows int `json:"totalRows"`
	Urls      struct {
		NextPage string `json:"nextPage"`
	} `json:"urls"`
}

// v2PageMetadata is used to compute the total pages and the page number
// when reading pages using the client.NextPage() function
type v2PageMetadata struct {
	totalPages int
	pageNumber int
}

func (m v2PageMetadata) PageNumber() int {
	return m.pageNumber
}
func (m v2PageMetadata) TotalPages() int {
	return m.totalPages
}
func (m *v2PageMetadata) SetTotalPages(total int) {
	m.totalPages = total
}
func (m *v2PageMetadata) PageRead() {
	m.pageNumber++
}

// Pageable is the interface that structs should implement to become
// pageable and be able to use the client.NextPage() function
type Pageable interface {
	PageInfo() *V2Pagination
	ResetPaging()

	// all these functions are automatically implemented when attaching
	// the v2PageMetadata type into any Pageable struct, so attaching that
	// struct is a requirement
	PageRead()
	SetTotalPages(int)
	TotalPages() int
	PageNumber() int
}

// NextPage
//
// Use this function to access the next page from an API v2 endpoint, the provided
// response must implement the Pageable interface and when it is passed, it will
// be overwritten, if the response doesn't have paging information this function
// returns false and not error
//
// Usage: To iterate over all pages
//
// ```go
// var (
//
//	response = api.MachineDetailEntityResponse{}
//	err      = client.V2.Entities.Search(&response, api.SearchFilter{})
//
// )
//
//	for {
//			// Use information from response.Data
//			fmt.Printf("Data from page: %d\n", len(response.Data))
//
//			pageOk, err := client.NextPage(&response)
//			if err != nil {
//				fmt.Printf("Unable to access next page, error '%s'", err.Error())
//				break
//			}
//
//			if pageOk {
//				continue
//			}
//			break
//	}
//
// ```
func (c *Client) NextPage(p Pageable) (bool, error) {
	if p == nil {
		return false, nil
	}
	pagination := p.PageInfo()
	if pagination == nil {
		c.log.Info("pagination information not found")
		return false, nil
	}

	if pagination.Urls.NextPage == "" {
		return false, nil
	}

	if p.PageNumber() == 0 {
		// first page, initialize pagination metadata
		p.SetTotalPages(pagination.TotalRows / pagination.Rows)
		p.PageRead()
	}

	c.log.Info("pagination",
		zap.Int("page_number", p.PageNumber()),
		zap.Int("total_pages", p.TotalPages()),
		zap.Int("rows", pagination.Rows),
		zap.Int("total_rows", pagination.TotalRows),
		zap.String("next_page", pagination.Urls.NextPage),
	)

	pageURL, err := url.Parse(pagination.Urls.NextPage)
	if err != nil {
		return false, errors.Wrap(err, "unable to parse next page url")
	}
	// some NextPage values have query parameters which should be concatenated
	path := pageURL.Path
	if len(pageURL.Query()) > 0 {
		path += fmt.Sprintf("?%s", pageURL.Query().Encode())
	}

	p.ResetPaging()
	c.log.Info("pagination reset")
	err = c.RequestDecoder("GET", path, nil, p)
	p.PageRead()
	return true, err
}
