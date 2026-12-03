// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetWafQuotaResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetQuota(v *GetWafQuotaResponseBodyQuota) *GetWafQuotaResponseBody
	GetQuota() *GetWafQuotaResponseBodyQuota
	SetRequestId(v string) *GetWafQuotaResponseBody
	GetRequestId() *string
}

type GetWafQuotaResponseBody struct {
	// The returned quota information.
	Quota *GetWafQuotaResponseBodyQuota `json:"Quota,omitempty" xml:"Quota,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 36af3fcc-43d0-441c-86b1-428951dc8225
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetWafQuotaResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetWafQuotaResponseBody) GoString() string {
	return s.String()
}

func (s *GetWafQuotaResponseBody) GetQuota() *GetWafQuotaResponseBodyQuota {
	return s.Quota
}

func (s *GetWafQuotaResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetWafQuotaResponseBody) SetQuota(v *GetWafQuotaResponseBodyQuota) *GetWafQuotaResponseBody {
	s.Quota = v
	return s
}

func (s *GetWafQuotaResponseBody) SetRequestId(v string) *GetWafQuotaResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetWafQuotaResponseBody) Validate() error {
	if s.Quota != nil {
		if err := s.Quota.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetWafQuotaResponseBodyQuota struct {
	// The quota information for CAPTCHA rules.
	Captcha *GetWafQuotaResponseBodyQuotaCaptcha `json:"Captcha,omitempty" xml:"Captcha,omitempty" type:"Struct"`
	// The quota information for custom lists.
	List *GetWafQuotaResponseBodyQuotaList `json:"List,omitempty" xml:"List,omitempty" type:"Struct"`
	// The quota information for WAF managed rule groups.
	ManagedRulesGroup *GetWafQuotaResponseBodyQuotaManagedRulesGroup `json:"ManagedRulesGroup,omitempty" xml:"ManagedRulesGroup,omitempty" type:"Struct"`
	// The quota information for custom response pages.
	Page *GetWafQuotaResponseBodyQuotaPage `json:"Page,omitempty" xml:"Page,omitempty" type:"Struct"`
	// The quota information for scenario-specific protection.
	ScenePolicy *GetWafQuotaResponseBodyQuotaScenePolicy `json:"ScenePolicy,omitempty" xml:"ScenePolicy,omitempty" type:"Struct"`
	// The quota information for slider CAPTCHA pages.
	SliderCaptchaPage *GetWafQuotaResponseBodyQuotaSliderCaptchaPage `json:"SliderCaptchaPage,omitempty" xml:"SliderCaptchaPage,omitempty" type:"Struct"`
}

func (s GetWafQuotaResponseBodyQuota) String() string {
	return dara.Prettify(s)
}

func (s GetWafQuotaResponseBodyQuota) GoString() string {
	return s.String()
}

func (s *GetWafQuotaResponseBodyQuota) GetCaptcha() *GetWafQuotaResponseBodyQuotaCaptcha {
	return s.Captcha
}

func (s *GetWafQuotaResponseBodyQuota) GetList() *GetWafQuotaResponseBodyQuotaList {
	return s.List
}

func (s *GetWafQuotaResponseBodyQuota) GetManagedRulesGroup() *GetWafQuotaResponseBodyQuotaManagedRulesGroup {
	return s.ManagedRulesGroup
}

func (s *GetWafQuotaResponseBodyQuota) GetPage() *GetWafQuotaResponseBodyQuotaPage {
	return s.Page
}

func (s *GetWafQuotaResponseBodyQuota) GetScenePolicy() *GetWafQuotaResponseBodyQuotaScenePolicy {
	return s.ScenePolicy
}

func (s *GetWafQuotaResponseBodyQuota) GetSliderCaptchaPage() *GetWafQuotaResponseBodyQuotaSliderCaptchaPage {
	return s.SliderCaptchaPage
}

func (s *GetWafQuotaResponseBodyQuota) SetCaptcha(v *GetWafQuotaResponseBodyQuotaCaptcha) *GetWafQuotaResponseBodyQuota {
	s.Captcha = v
	return s
}

func (s *GetWafQuotaResponseBodyQuota) SetList(v *GetWafQuotaResponseBodyQuotaList) *GetWafQuotaResponseBodyQuota {
	s.List = v
	return s
}

func (s *GetWafQuotaResponseBodyQuota) SetManagedRulesGroup(v *GetWafQuotaResponseBodyQuotaManagedRulesGroup) *GetWafQuotaResponseBodyQuota {
	s.ManagedRulesGroup = v
	return s
}

func (s *GetWafQuotaResponseBodyQuota) SetPage(v *GetWafQuotaResponseBodyQuotaPage) *GetWafQuotaResponseBodyQuota {
	s.Page = v
	return s
}

func (s *GetWafQuotaResponseBodyQuota) SetScenePolicy(v *GetWafQuotaResponseBodyQuotaScenePolicy) *GetWafQuotaResponseBodyQuota {
	s.ScenePolicy = v
	return s
}

func (s *GetWafQuotaResponseBodyQuota) SetSliderCaptchaPage(v *GetWafQuotaResponseBodyQuotaSliderCaptchaPage) *GetWafQuotaResponseBodyQuota {
	s.SliderCaptchaPage = v
	return s
}

func (s *GetWafQuotaResponseBodyQuota) Validate() error {
	if s.Captcha != nil {
		if err := s.Captcha.Validate(); err != nil {
			return err
		}
	}
	if s.List != nil {
		if err := s.List.Validate(); err != nil {
			return err
		}
	}
	if s.ManagedRulesGroup != nil {
		if err := s.ManagedRulesGroup.Validate(); err != nil {
			return err
		}
	}
	if s.Page != nil {
		if err := s.Page.Validate(); err != nil {
			return err
		}
	}
	if s.ScenePolicy != nil {
		if err := s.ScenePolicy.Validate(); err != nil {
			return err
		}
	}
	if s.SliderCaptchaPage != nil {
		if err := s.SliderCaptchaPage.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetWafQuotaResponseBodyQuotaCaptcha struct {
	// Indicates whether CAPTCHA rules are enabled.
	Enable *bool `json:"Enable,omitempty" xml:"Enable,omitempty"`
	// The total quantity quota of allowed CAPTCHA rules.
	NumberTotal *WafQuotaInteger `json:"NumberTotal,omitempty" xml:"NumberTotal,omitempty"`
}

func (s GetWafQuotaResponseBodyQuotaCaptcha) String() string {
	return dara.Prettify(s)
}

func (s GetWafQuotaResponseBodyQuotaCaptcha) GoString() string {
	return s.String()
}

func (s *GetWafQuotaResponseBodyQuotaCaptcha) GetEnable() *bool {
	return s.Enable
}

func (s *GetWafQuotaResponseBodyQuotaCaptcha) GetNumberTotal() *WafQuotaInteger {
	return s.NumberTotal
}

func (s *GetWafQuotaResponseBodyQuotaCaptcha) SetEnable(v bool) *GetWafQuotaResponseBodyQuotaCaptcha {
	s.Enable = &v
	return s
}

func (s *GetWafQuotaResponseBodyQuotaCaptcha) SetNumberTotal(v *WafQuotaInteger) *GetWafQuotaResponseBodyQuotaCaptcha {
	s.NumberTotal = v
	return s
}

func (s *GetWafQuotaResponseBodyQuotaCaptcha) Validate() error {
	if s.NumberTotal != nil {
		if err := s.NumberTotal.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetWafQuotaResponseBodyQuotaList struct {
	// Indicates whether custom lists are enabled.
	Enable *bool `json:"Enable,omitempty" xml:"Enable,omitempty"`
	// The object that contains the quota information for each item type in custom lists.
	Items map[string]*QuotaListItemsValue `json:"Items,omitempty" xml:"Items,omitempty"`
	// The quantity quota of allowed items in each custom list.
	NumberItemsPerList *WafQuotaInteger `json:"NumberItemsPerList,omitempty" xml:"NumberItemsPerList,omitempty"`
	// The total quantity quota of allowed items across all custom lists.
	NumberItemsTotal *WafQuotaInteger `json:"NumberItemsTotal,omitempty" xml:"NumberItemsTotal,omitempty"`
	// The total quantity quota of allowed custom lists.
	NumberTotal *WafQuotaInteger `json:"NumberTotal,omitempty" xml:"NumberTotal,omitempty"`
}

func (s GetWafQuotaResponseBodyQuotaList) String() string {
	return dara.Prettify(s)
}

func (s GetWafQuotaResponseBodyQuotaList) GoString() string {
	return s.String()
}

func (s *GetWafQuotaResponseBodyQuotaList) GetEnable() *bool {
	return s.Enable
}

func (s *GetWafQuotaResponseBodyQuotaList) GetItems() map[string]*QuotaListItemsValue {
	return s.Items
}

func (s *GetWafQuotaResponseBodyQuotaList) GetNumberItemsPerList() *WafQuotaInteger {
	return s.NumberItemsPerList
}

func (s *GetWafQuotaResponseBodyQuotaList) GetNumberItemsTotal() *WafQuotaInteger {
	return s.NumberItemsTotal
}

func (s *GetWafQuotaResponseBodyQuotaList) GetNumberTotal() *WafQuotaInteger {
	return s.NumberTotal
}

func (s *GetWafQuotaResponseBodyQuotaList) SetEnable(v bool) *GetWafQuotaResponseBodyQuotaList {
	s.Enable = &v
	return s
}

func (s *GetWafQuotaResponseBodyQuotaList) SetItems(v map[string]*QuotaListItemsValue) *GetWafQuotaResponseBodyQuotaList {
	s.Items = v
	return s
}

func (s *GetWafQuotaResponseBodyQuotaList) SetNumberItemsPerList(v *WafQuotaInteger) *GetWafQuotaResponseBodyQuotaList {
	s.NumberItemsPerList = v
	return s
}

func (s *GetWafQuotaResponseBodyQuotaList) SetNumberItemsTotal(v *WafQuotaInteger) *GetWafQuotaResponseBodyQuotaList {
	s.NumberItemsTotal = v
	return s
}

func (s *GetWafQuotaResponseBodyQuotaList) SetNumberTotal(v *WafQuotaInteger) *GetWafQuotaResponseBodyQuotaList {
	s.NumberTotal = v
	return s
}

func (s *GetWafQuotaResponseBodyQuotaList) Validate() error {
	if s.NumberItemsPerList != nil {
		if err := s.NumberItemsPerList.Validate(); err != nil {
			return err
		}
	}
	if s.NumberItemsTotal != nil {
		if err := s.NumberItemsTotal.Validate(); err != nil {
			return err
		}
	}
	if s.NumberTotal != nil {
		if err := s.NumberTotal.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetWafQuotaResponseBodyQuotaManagedRulesGroup struct {
	// Indicates whether WAF managed rule groups are enabled.
	Enable *bool `json:"Enable,omitempty" xml:"Enable,omitempty"`
	// The total quantity quota of allowed WAF managed rule groups.
	NumberTotal *WafQuotaInteger `json:"NumberTotal,omitempty" xml:"NumberTotal,omitempty"`
}

func (s GetWafQuotaResponseBodyQuotaManagedRulesGroup) String() string {
	return dara.Prettify(s)
}

func (s GetWafQuotaResponseBodyQuotaManagedRulesGroup) GoString() string {
	return s.String()
}

func (s *GetWafQuotaResponseBodyQuotaManagedRulesGroup) GetEnable() *bool {
	return s.Enable
}

func (s *GetWafQuotaResponseBodyQuotaManagedRulesGroup) GetNumberTotal() *WafQuotaInteger {
	return s.NumberTotal
}

func (s *GetWafQuotaResponseBodyQuotaManagedRulesGroup) SetEnable(v bool) *GetWafQuotaResponseBodyQuotaManagedRulesGroup {
	s.Enable = &v
	return s
}

func (s *GetWafQuotaResponseBodyQuotaManagedRulesGroup) SetNumberTotal(v *WafQuotaInteger) *GetWafQuotaResponseBodyQuotaManagedRulesGroup {
	s.NumberTotal = v
	return s
}

func (s *GetWafQuotaResponseBodyQuotaManagedRulesGroup) Validate() error {
	if s.NumberTotal != nil {
		if err := s.NumberTotal.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetWafQuotaResponseBodyQuotaPage struct {
	// The object that contains the quota information for each Content-Type in custom response pages.
	ContentTypes map[string]*QuotaPageContentTypesValue `json:"ContentTypes,omitempty" xml:"ContentTypes,omitempty"`
	// Indicates whether custom response pages are enabled.
	Enable *bool `json:"Enable,omitempty" xml:"Enable,omitempty"`
	// The total quantity quota of allowed custom response pages.
	NumberTotal *WafQuotaInteger `json:"NumberTotal,omitempty" xml:"NumberTotal,omitempty"`
}

func (s GetWafQuotaResponseBodyQuotaPage) String() string {
	return dara.Prettify(s)
}

func (s GetWafQuotaResponseBodyQuotaPage) GoString() string {
	return s.String()
}

func (s *GetWafQuotaResponseBodyQuotaPage) GetContentTypes() map[string]*QuotaPageContentTypesValue {
	return s.ContentTypes
}

func (s *GetWafQuotaResponseBodyQuotaPage) GetEnable() *bool {
	return s.Enable
}

func (s *GetWafQuotaResponseBodyQuotaPage) GetNumberTotal() *WafQuotaInteger {
	return s.NumberTotal
}

func (s *GetWafQuotaResponseBodyQuotaPage) SetContentTypes(v map[string]*QuotaPageContentTypesValue) *GetWafQuotaResponseBodyQuotaPage {
	s.ContentTypes = v
	return s
}

func (s *GetWafQuotaResponseBodyQuotaPage) SetEnable(v bool) *GetWafQuotaResponseBodyQuotaPage {
	s.Enable = &v
	return s
}

func (s *GetWafQuotaResponseBodyQuotaPage) SetNumberTotal(v *WafQuotaInteger) *GetWafQuotaResponseBodyQuotaPage {
	s.NumberTotal = v
	return s
}

func (s *GetWafQuotaResponseBodyQuotaPage) Validate() error {
	if s.NumberTotal != nil {
		if err := s.NumberTotal.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetWafQuotaResponseBodyQuotaScenePolicy struct {
	// Indicates whether the scenario-specific protection feature is enabled.
	Enable *bool `json:"Enable,omitempty" xml:"Enable,omitempty"`
	// The total quantity quota of allowed scenario-specific protection rules.
	NumberTotal *WafQuotaInteger `json:"NumberTotal,omitempty" xml:"NumberTotal,omitempty"`
}

func (s GetWafQuotaResponseBodyQuotaScenePolicy) String() string {
	return dara.Prettify(s)
}

func (s GetWafQuotaResponseBodyQuotaScenePolicy) GoString() string {
	return s.String()
}

func (s *GetWafQuotaResponseBodyQuotaScenePolicy) GetEnable() *bool {
	return s.Enable
}

func (s *GetWafQuotaResponseBodyQuotaScenePolicy) GetNumberTotal() *WafQuotaInteger {
	return s.NumberTotal
}

func (s *GetWafQuotaResponseBodyQuotaScenePolicy) SetEnable(v bool) *GetWafQuotaResponseBodyQuotaScenePolicy {
	s.Enable = &v
	return s
}

func (s *GetWafQuotaResponseBodyQuotaScenePolicy) SetNumberTotal(v *WafQuotaInteger) *GetWafQuotaResponseBodyQuotaScenePolicy {
	s.NumberTotal = v
	return s
}

func (s *GetWafQuotaResponseBodyQuotaScenePolicy) Validate() error {
	if s.NumberTotal != nil {
		if err := s.NumberTotal.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetWafQuotaResponseBodyQuotaSliderCaptchaPage struct {
	// The switch for slider CAPTCHA pages.
	Enable *bool `json:"Enable,omitempty" xml:"Enable,omitempty"`
	// The quantity quota for slider CAPTCHA pages.
	NumberTotal *WafQuotaInteger `json:"NumberTotal,omitempty" xml:"NumberTotal,omitempty"`
}

func (s GetWafQuotaResponseBodyQuotaSliderCaptchaPage) String() string {
	return dara.Prettify(s)
}

func (s GetWafQuotaResponseBodyQuotaSliderCaptchaPage) GoString() string {
	return s.String()
}

func (s *GetWafQuotaResponseBodyQuotaSliderCaptchaPage) GetEnable() *bool {
	return s.Enable
}

func (s *GetWafQuotaResponseBodyQuotaSliderCaptchaPage) GetNumberTotal() *WafQuotaInteger {
	return s.NumberTotal
}

func (s *GetWafQuotaResponseBodyQuotaSliderCaptchaPage) SetEnable(v bool) *GetWafQuotaResponseBodyQuotaSliderCaptchaPage {
	s.Enable = &v
	return s
}

func (s *GetWafQuotaResponseBodyQuotaSliderCaptchaPage) SetNumberTotal(v *WafQuotaInteger) *GetWafQuotaResponseBodyQuotaSliderCaptchaPage {
	s.NumberTotal = v
	return s
}

func (s *GetWafQuotaResponseBodyQuotaSliderCaptchaPage) Validate() error {
	if s.NumberTotal != nil {
		if err := s.NumberTotal.Validate(); err != nil {
			return err
		}
	}
	return nil
}
