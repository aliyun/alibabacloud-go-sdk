// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertRuleTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertType(v string) *ListAlertRuleTemplateRequest
	GetAlertType() *string
	SetDatasource(v string) *ListAlertRuleTemplateRequest
	GetDatasource() *string
	SetFilterBody(v string) *ListAlertRuleTemplateRequest
	GetFilterBody() *string
	SetIsSystem(v int32) *ListAlertRuleTemplateRequest
	GetIsSystem() *int32
	SetLabel(v string) *ListAlertRuleTemplateRequest
	GetLabel() *string
	SetLabels(v string) *ListAlertRuleTemplateRequest
	GetLabels() *string
	SetLang(v string) *ListAlertRuleTemplateRequest
	GetLang() *string
	SetMaxResults(v int32) *ListAlertRuleTemplateRequest
	GetMaxResults() *int32
	SetNamespace(v string) *ListAlertRuleTemplateRequest
	GetNamespace() *string
	SetNextToken(v string) *ListAlertRuleTemplateRequest
	GetNextToken() *string
	SetPageNumber(v int32) *ListAlertRuleTemplateRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListAlertRuleTemplateRequest
	GetPageSize() *int32
	SetProductCategory(v string) *ListAlertRuleTemplateRequest
	GetProductCategory() *string
	SetResourceGroupId(v string) *ListAlertRuleTemplateRequest
	GetResourceGroupId() *string
	SetScenes(v string) *ListAlertRuleTemplateRequest
	GetScenes() *string
	SetSchemaVersion(v string) *ListAlertRuleTemplateRequest
	GetSchemaVersion() *string
	SetSubType(v string) *ListAlertRuleTemplateRequest
	GetSubType() *string
	SetTags(v []*Tag) *ListAlertRuleTemplateRequest
	GetTags() []*Tag
	SetTemplateName(v string) *ListAlertRuleTemplateRequest
	GetTemplateName() *string
	SetUuid(v string) *ListAlertRuleTemplateRequest
	GetUuid() *string
}

type ListAlertRuleTemplateRequest struct {
	// The filter condition for the alert type. Performs an exact match on the alertType of the template. Examples: SLS, APM, Prometheus, CMS, and RUM.
	//
	// example:
	//
	// CMS
	AlertType *string `json:"alertType,omitempty" xml:"alertType,omitempty"`
	// The filter condition for the data source type. Performs an exact match and ignores case. A non-empty filter.datasourceType.eq in filterBody takes precedence over this parameter.
	//
	// example:
	//
	// PROMETHEUS
	Datasource *string `json:"datasource,omitempty" xml:"datasource,omitempty"`
	// The combined filter conditions in the form of a JSON string. Supports filter.datasourceType.eq, as well as entityDomain.eq, entityType.in, entityType.notIn, namespace.eq, and productCategory.eq under filter.observeResourceConfig. Conditions at the same level are combined by using the AND logic. Non-empty conditions for the data source, namespace, and service category take precedence over the corresponding query parameters.
	//
	// example:
	//
	// {"filter":{"datasourceType":{"eq":"PROMETHEUS"}}}
	FilterBody *string `json:"filterBody,omitempty" xml:"filterBody,omitempty"`
	// The source of the template. A value of 0 indicates custom templates of the current user, including synchronized ARMS templates. A value of 1 indicates system templates. Default value: 0.
	//
	// example:
	//
	// 0
	IsSystem *int32 `json:"isSystem,omitempty" xml:"isSystem,omitempty"`
	// The compatible label filter parameter. The value is a JSON object string consisting of label key-value pairs. Multiple key-value pairs must be matched at the same time. If the labels parameter is also specified and not empty, the labels parameter takes precedence.
	//
	// example:
	//
	// {"env":"prod"}
	Label *string `json:"label,omitempty" xml:"label,omitempty"`
	// The label filter condition.
	//
	// example:
	//
	// {"env":"prod"}
	Labels *string `json:"labels,omitempty" xml:"labels,omitempty"`
	// The display language for system templates. This parameter takes effect only when isSystem is set to 1. A value of zh indicates Chinese, and en indicates English. Default value: zh. Values such as en-US and en_US are also processed as English. Other values fall back to Chinese.
	//
	// example:
	//
	// zh
	Lang *string `json:"lang,omitempty" xml:"lang,omitempty"`
	// This parameter is not used for pagination in the current template query. Use pageSize to specify the number of items per page.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The CloudMonitor product namespace of the template. Performs an exact match based on the value. If this parameter is not specified, no filtering is performed based on the namespace.
	//
	// example:
	//
	// acs_ecs_dashboard
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
	// This parameter is not used for pagination in the current template query. Use pageNumber to specify the page number.
	//
	// example:
	//
	// Mit2bmtzZGpodDQzby01dTQ5OHU2aGZkanMma2J2Z2ZqZXI=
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The page number for the paging query. Default value: 1. If you specify 0, the value is processed as 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of templates to return per page. Default value: 20. If you specify a value less than 1, the value is processed as 20. If you specify a value greater than 100, the value is processed as 100.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The cloud service category of the template. Performs an exact match based on the value. If this parameter is not specified, no filtering is performed based on the service category.
	//
	// example:
	//
	// ecs
	ProductCategory *string `json:"productCategory,omitempty" xml:"productCategory,omitempty"`
	// The exact filter condition based on the resource group to which the custom v2 template belongs. This condition is executed together with tag and business conditions before pagination. System and Runbook templates do not match resource group conditions.
	//
	// example:
	//
	// rg-example
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
	// The keyword for filtering applicable scenarios of the template. Performs a partial match on the scenario content.
	//
	// example:
	//
	// Runbook
	Scenes *string `json:"scenes,omitempty" xml:"scenes,omitempty"`
	// The historical compatibility parameter. This parameter is not used for filtering and does not change the response format. The returned ruleConfigs uniformly use the v2 format.
	//
	// example:
	//
	// v2
	SchemaVersion *string `json:"schemaVersion,omitempty" xml:"schemaVersion,omitempty"`
	// The filter condition for the template subtype. Performs an exact match on the subType of the template.
	//
	// example:
	//
	// acs.ecs.instance
	SubType *string `json:"subType,omitempty" xml:"subType,omitempty"`
	// The JSON array of user tags, such as [{"key":"env","value":"prod"}]. You can specify up to 20 tags. The key and value can be up to 64 characters in length. The key cannot be empty, duplicate, start with an underscore (_), or be acs:rm:rgId. All tag and resource group conditions are matched by using the exact AND logic and are executed together with existing business filters before pagination. System and Runbook templates do not match tag conditions.
	//
	// example:
	//
	// [{"key":"env","value":"prod"}]
	Tags []*Tag `json:"tags,omitempty" xml:"tags,omitempty" type:"Repeated"`
	// The keyword for filtering template names. Performs a partial match on the template name.
	//
	// example:
	//
	// ECS CPU usage alert template
	TemplateName *string `json:"templateName,omitempty" xml:"templateName,omitempty"`
	// The UUID of the template. If this parameter is not empty, an exact query is performed based on the UUID, and other filter and pagination conditions are ignored. Only templates that you have permissions to read are returned, and a maximum of one result is returned.
	//
	// example:
	//
	// template-2a5f9e12-9e4c-4eb4-96e5-22f64e46b213
	Uuid *string `json:"uuid,omitempty" xml:"uuid,omitempty"`
}

func (s ListAlertRuleTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRuleTemplateRequest) GoString() string {
	return s.String()
}

func (s *ListAlertRuleTemplateRequest) GetAlertType() *string {
	return s.AlertType
}

func (s *ListAlertRuleTemplateRequest) GetDatasource() *string {
	return s.Datasource
}

func (s *ListAlertRuleTemplateRequest) GetFilterBody() *string {
	return s.FilterBody
}

func (s *ListAlertRuleTemplateRequest) GetIsSystem() *int32 {
	return s.IsSystem
}

func (s *ListAlertRuleTemplateRequest) GetLabel() *string {
	return s.Label
}

func (s *ListAlertRuleTemplateRequest) GetLabels() *string {
	return s.Labels
}

func (s *ListAlertRuleTemplateRequest) GetLang() *string {
	return s.Lang
}

func (s *ListAlertRuleTemplateRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAlertRuleTemplateRequest) GetNamespace() *string {
	return s.Namespace
}

func (s *ListAlertRuleTemplateRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAlertRuleTemplateRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListAlertRuleTemplateRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAlertRuleTemplateRequest) GetProductCategory() *string {
	return s.ProductCategory
}

func (s *ListAlertRuleTemplateRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListAlertRuleTemplateRequest) GetScenes() *string {
	return s.Scenes
}

func (s *ListAlertRuleTemplateRequest) GetSchemaVersion() *string {
	return s.SchemaVersion
}

func (s *ListAlertRuleTemplateRequest) GetSubType() *string {
	return s.SubType
}

func (s *ListAlertRuleTemplateRequest) GetTags() []*Tag {
	return s.Tags
}

func (s *ListAlertRuleTemplateRequest) GetTemplateName() *string {
	return s.TemplateName
}

func (s *ListAlertRuleTemplateRequest) GetUuid() *string {
	return s.Uuid
}

func (s *ListAlertRuleTemplateRequest) SetAlertType(v string) *ListAlertRuleTemplateRequest {
	s.AlertType = &v
	return s
}

func (s *ListAlertRuleTemplateRequest) SetDatasource(v string) *ListAlertRuleTemplateRequest {
	s.Datasource = &v
	return s
}

func (s *ListAlertRuleTemplateRequest) SetFilterBody(v string) *ListAlertRuleTemplateRequest {
	s.FilterBody = &v
	return s
}

func (s *ListAlertRuleTemplateRequest) SetIsSystem(v int32) *ListAlertRuleTemplateRequest {
	s.IsSystem = &v
	return s
}

func (s *ListAlertRuleTemplateRequest) SetLabel(v string) *ListAlertRuleTemplateRequest {
	s.Label = &v
	return s
}

func (s *ListAlertRuleTemplateRequest) SetLabels(v string) *ListAlertRuleTemplateRequest {
	s.Labels = &v
	return s
}

func (s *ListAlertRuleTemplateRequest) SetLang(v string) *ListAlertRuleTemplateRequest {
	s.Lang = &v
	return s
}

func (s *ListAlertRuleTemplateRequest) SetMaxResults(v int32) *ListAlertRuleTemplateRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAlertRuleTemplateRequest) SetNamespace(v string) *ListAlertRuleTemplateRequest {
	s.Namespace = &v
	return s
}

func (s *ListAlertRuleTemplateRequest) SetNextToken(v string) *ListAlertRuleTemplateRequest {
	s.NextToken = &v
	return s
}

func (s *ListAlertRuleTemplateRequest) SetPageNumber(v int32) *ListAlertRuleTemplateRequest {
	s.PageNumber = &v
	return s
}

func (s *ListAlertRuleTemplateRequest) SetPageSize(v int32) *ListAlertRuleTemplateRequest {
	s.PageSize = &v
	return s
}

func (s *ListAlertRuleTemplateRequest) SetProductCategory(v string) *ListAlertRuleTemplateRequest {
	s.ProductCategory = &v
	return s
}

func (s *ListAlertRuleTemplateRequest) SetResourceGroupId(v string) *ListAlertRuleTemplateRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ListAlertRuleTemplateRequest) SetScenes(v string) *ListAlertRuleTemplateRequest {
	s.Scenes = &v
	return s
}

func (s *ListAlertRuleTemplateRequest) SetSchemaVersion(v string) *ListAlertRuleTemplateRequest {
	s.SchemaVersion = &v
	return s
}

func (s *ListAlertRuleTemplateRequest) SetSubType(v string) *ListAlertRuleTemplateRequest {
	s.SubType = &v
	return s
}

func (s *ListAlertRuleTemplateRequest) SetTags(v []*Tag) *ListAlertRuleTemplateRequest {
	s.Tags = v
	return s
}

func (s *ListAlertRuleTemplateRequest) SetTemplateName(v string) *ListAlertRuleTemplateRequest {
	s.TemplateName = &v
	return s
}

func (s *ListAlertRuleTemplateRequest) SetUuid(v string) *ListAlertRuleTemplateRequest {
	s.Uuid = &v
	return s
}

func (s *ListAlertRuleTemplateRequest) Validate() error {
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
