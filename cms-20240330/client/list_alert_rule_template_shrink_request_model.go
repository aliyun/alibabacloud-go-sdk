// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertRuleTemplateShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertType(v string) *ListAlertRuleTemplateShrinkRequest
	GetAlertType() *string
	SetDatasource(v string) *ListAlertRuleTemplateShrinkRequest
	GetDatasource() *string
	SetFilterBody(v string) *ListAlertRuleTemplateShrinkRequest
	GetFilterBody() *string
	SetIsSystem(v int32) *ListAlertRuleTemplateShrinkRequest
	GetIsSystem() *int32
	SetLabel(v string) *ListAlertRuleTemplateShrinkRequest
	GetLabel() *string
	SetLabels(v string) *ListAlertRuleTemplateShrinkRequest
	GetLabels() *string
	SetLang(v string) *ListAlertRuleTemplateShrinkRequest
	GetLang() *string
	SetMaxResults(v int32) *ListAlertRuleTemplateShrinkRequest
	GetMaxResults() *int32
	SetNamespace(v string) *ListAlertRuleTemplateShrinkRequest
	GetNamespace() *string
	SetNextToken(v string) *ListAlertRuleTemplateShrinkRequest
	GetNextToken() *string
	SetPageNumber(v int32) *ListAlertRuleTemplateShrinkRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListAlertRuleTemplateShrinkRequest
	GetPageSize() *int32
	SetProductCategory(v string) *ListAlertRuleTemplateShrinkRequest
	GetProductCategory() *string
	SetResourceGroupId(v string) *ListAlertRuleTemplateShrinkRequest
	GetResourceGroupId() *string
	SetScenes(v string) *ListAlertRuleTemplateShrinkRequest
	GetScenes() *string
	SetSchemaVersion(v string) *ListAlertRuleTemplateShrinkRequest
	GetSchemaVersion() *string
	SetSubType(v string) *ListAlertRuleTemplateShrinkRequest
	GetSubType() *string
	SetTagsShrink(v string) *ListAlertRuleTemplateShrinkRequest
	GetTagsShrink() *string
	SetTemplateName(v string) *ListAlertRuleTemplateShrinkRequest
	GetTemplateName() *string
	SetUuid(v string) *ListAlertRuleTemplateShrinkRequest
	GetUuid() *string
}

type ListAlertRuleTemplateShrinkRequest struct {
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
	TagsShrink *string `json:"tags,omitempty" xml:"tags,omitempty"`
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

func (s ListAlertRuleTemplateShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRuleTemplateShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListAlertRuleTemplateShrinkRequest) GetAlertType() *string {
	return s.AlertType
}

func (s *ListAlertRuleTemplateShrinkRequest) GetDatasource() *string {
	return s.Datasource
}

func (s *ListAlertRuleTemplateShrinkRequest) GetFilterBody() *string {
	return s.FilterBody
}

func (s *ListAlertRuleTemplateShrinkRequest) GetIsSystem() *int32 {
	return s.IsSystem
}

func (s *ListAlertRuleTemplateShrinkRequest) GetLabel() *string {
	return s.Label
}

func (s *ListAlertRuleTemplateShrinkRequest) GetLabels() *string {
	return s.Labels
}

func (s *ListAlertRuleTemplateShrinkRequest) GetLang() *string {
	return s.Lang
}

func (s *ListAlertRuleTemplateShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAlertRuleTemplateShrinkRequest) GetNamespace() *string {
	return s.Namespace
}

func (s *ListAlertRuleTemplateShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAlertRuleTemplateShrinkRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListAlertRuleTemplateShrinkRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAlertRuleTemplateShrinkRequest) GetProductCategory() *string {
	return s.ProductCategory
}

func (s *ListAlertRuleTemplateShrinkRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListAlertRuleTemplateShrinkRequest) GetScenes() *string {
	return s.Scenes
}

func (s *ListAlertRuleTemplateShrinkRequest) GetSchemaVersion() *string {
	return s.SchemaVersion
}

func (s *ListAlertRuleTemplateShrinkRequest) GetSubType() *string {
	return s.SubType
}

func (s *ListAlertRuleTemplateShrinkRequest) GetTagsShrink() *string {
	return s.TagsShrink
}

func (s *ListAlertRuleTemplateShrinkRequest) GetTemplateName() *string {
	return s.TemplateName
}

func (s *ListAlertRuleTemplateShrinkRequest) GetUuid() *string {
	return s.Uuid
}

func (s *ListAlertRuleTemplateShrinkRequest) SetAlertType(v string) *ListAlertRuleTemplateShrinkRequest {
	s.AlertType = &v
	return s
}

func (s *ListAlertRuleTemplateShrinkRequest) SetDatasource(v string) *ListAlertRuleTemplateShrinkRequest {
	s.Datasource = &v
	return s
}

func (s *ListAlertRuleTemplateShrinkRequest) SetFilterBody(v string) *ListAlertRuleTemplateShrinkRequest {
	s.FilterBody = &v
	return s
}

func (s *ListAlertRuleTemplateShrinkRequest) SetIsSystem(v int32) *ListAlertRuleTemplateShrinkRequest {
	s.IsSystem = &v
	return s
}

func (s *ListAlertRuleTemplateShrinkRequest) SetLabel(v string) *ListAlertRuleTemplateShrinkRequest {
	s.Label = &v
	return s
}

func (s *ListAlertRuleTemplateShrinkRequest) SetLabels(v string) *ListAlertRuleTemplateShrinkRequest {
	s.Labels = &v
	return s
}

func (s *ListAlertRuleTemplateShrinkRequest) SetLang(v string) *ListAlertRuleTemplateShrinkRequest {
	s.Lang = &v
	return s
}

func (s *ListAlertRuleTemplateShrinkRequest) SetMaxResults(v int32) *ListAlertRuleTemplateShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAlertRuleTemplateShrinkRequest) SetNamespace(v string) *ListAlertRuleTemplateShrinkRequest {
	s.Namespace = &v
	return s
}

func (s *ListAlertRuleTemplateShrinkRequest) SetNextToken(v string) *ListAlertRuleTemplateShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *ListAlertRuleTemplateShrinkRequest) SetPageNumber(v int32) *ListAlertRuleTemplateShrinkRequest {
	s.PageNumber = &v
	return s
}

func (s *ListAlertRuleTemplateShrinkRequest) SetPageSize(v int32) *ListAlertRuleTemplateShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *ListAlertRuleTemplateShrinkRequest) SetProductCategory(v string) *ListAlertRuleTemplateShrinkRequest {
	s.ProductCategory = &v
	return s
}

func (s *ListAlertRuleTemplateShrinkRequest) SetResourceGroupId(v string) *ListAlertRuleTemplateShrinkRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ListAlertRuleTemplateShrinkRequest) SetScenes(v string) *ListAlertRuleTemplateShrinkRequest {
	s.Scenes = &v
	return s
}

func (s *ListAlertRuleTemplateShrinkRequest) SetSchemaVersion(v string) *ListAlertRuleTemplateShrinkRequest {
	s.SchemaVersion = &v
	return s
}

func (s *ListAlertRuleTemplateShrinkRequest) SetSubType(v string) *ListAlertRuleTemplateShrinkRequest {
	s.SubType = &v
	return s
}

func (s *ListAlertRuleTemplateShrinkRequest) SetTagsShrink(v string) *ListAlertRuleTemplateShrinkRequest {
	s.TagsShrink = &v
	return s
}

func (s *ListAlertRuleTemplateShrinkRequest) SetTemplateName(v string) *ListAlertRuleTemplateShrinkRequest {
	s.TemplateName = &v
	return s
}

func (s *ListAlertRuleTemplateShrinkRequest) SetUuid(v string) *ListAlertRuleTemplateShrinkRequest {
	s.Uuid = &v
	return s
}

func (s *ListAlertRuleTemplateShrinkRequest) Validate() error {
	return dara.Validate(s)
}
