// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetExtensionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetExtension(v *GetExtensionResponseBodyExtension) *GetExtensionResponseBody
	GetExtension() *GetExtensionResponseBodyExtension
	SetRequestId(v string) *GetExtensionResponseBody
	GetRequestId() *string
}

type GetExtensionResponseBody struct {
	// The detailed information about the extension. This object may not be returned if the specified code does not exist.
	Extension *GetExtensionResponseBodyExtension `json:"Extension,omitempty" xml:"Extension,omitempty" type:"Struct"`
	// The unique identifier of the request. Provide this value when you troubleshoot issues.
	//
	// example:
	//
	// 4BFA702A-9F6B-4ACF-81B5-0E6EF10EE822
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetExtensionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetExtensionResponseBody) GoString() string {
	return s.String()
}

func (s *GetExtensionResponseBody) GetExtension() *GetExtensionResponseBodyExtension {
	return s.Extension
}

func (s *GetExtensionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetExtensionResponseBody) SetExtension(v *GetExtensionResponseBodyExtension) *GetExtensionResponseBody {
	s.Extension = v
	return s
}

func (s *GetExtensionResponseBody) SetRequestId(v string) *GetExtensionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetExtensionResponseBody) Validate() error {
	if s.Extension != nil {
		if err := s.Extension.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetExtensionResponseBodyExtension struct {
	// The list of extension point events bound to the extension.
	BindEventList []*GetExtensionResponseBodyExtensionBindEventList `json:"BindEventList,omitempty" xml:"BindEventList,omitempty" type:"Repeated"`
	// The URL of the details page configured by the extension developer to view check details.
	//
	// example:
	//
	// https://example.com/sql-check/details
	DetailUrl *string `json:"DetailUrl,omitempty" xml:"DetailUrl,omitempty"`
	// The list of categories to which the events bound to the extension belong.
	EventCategoryList []*GetExtensionResponseBodyExtensionEventCategoryList `json:"EventCategoryList,omitempty" xml:"EventCategoryList,omitempty" type:"Repeated"`
	// The unique code of the extension. You can use this code to query details, or enable or disable the extension in a workspace.
	//
	// example:
	//
	// a12bc3456789426e9f013ab456789def
	ExtensionCode *string `json:"ExtensionCode,omitempty" xml:"ExtensionCode,omitempty"`
	// The feature description of the extension.
	//
	// example:
	//
	// Checks whether the code complies with team specifications before an SQL file is submitted
	ExtensionDesc *string `json:"ExtensionDesc,omitempty" xml:"ExtensionDesc,omitempty"`
	// The name of the extension.
	//
	// example:
	//
	// SQL submission specification check
	ExtensionName *string `json:"ExtensionName,omitempty" xml:"ExtensionName,omitempty"`
	// The URL of the help documentation for the extension.
	//
	// example:
	//
	// https://example.com/sql-check/guide
	HelpDocUrl *string `json:"HelpDocUrl,omitempty" xml:"HelpDocUrl,omitempty"`
	// The extension options defined by the developer, represented as a JSON string. For more information, see [Define options for an extension](https://www.alibabacloud.com/help/en/dataworks/user-guide/define-options-for-an-extension).
	//
	// example:
	//
	// {"type":"object","properties":{"maxLength":{"type":"string","title":"Maximum SQL length","x-decorator":"FormItem","x-component":"Input"}}}
	OptionSetting *string `json:"OptionSetting,omitempty" xml:"OptionSetting,omitempty"`
	// The parameter settings of the extension, which can be used to limit the scope of application. For more information, see [Configure extension parameters](https://www.alibabacloud.com/help/en/dataworks/user-guide/configure-extension-parameters).
	//
	// example:
	//
	// extension.project.disabled=123458
	ParameterSetting *string `json:"ParameterSetting,omitempty" xml:"ParameterSetting,omitempty"`
	// The ID of the test workspace specified during extension registration. To check whether the extension applies in a workspace, use the ID of the target workspace.
	//
	// example:
	//
	// 123457
	ProjectTesting *int64 `json:"ProjectTesting,omitempty" xml:"ProjectTesting,omitempty"`
	// The status of the extension. Valid values:
	//
	// - 0: testing.
	//
	// - 1: online.
	//
	// - 2: disabled.
	//
	// - 3: invalid.
	//
	// - 4: pending approval.
	//
	// - 5: approved.
	//
	// - 6: rejected.
	//
	// To check whether the extension is enabled in a workspace, call the ListEnabledExtensionsForProject operation.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetExtensionResponseBodyExtension) String() string {
	return dara.Prettify(s)
}

func (s GetExtensionResponseBodyExtension) GoString() string {
	return s.String()
}

func (s *GetExtensionResponseBodyExtension) GetBindEventList() []*GetExtensionResponseBodyExtensionBindEventList {
	return s.BindEventList
}

func (s *GetExtensionResponseBodyExtension) GetDetailUrl() *string {
	return s.DetailUrl
}

func (s *GetExtensionResponseBodyExtension) GetEventCategoryList() []*GetExtensionResponseBodyExtensionEventCategoryList {
	return s.EventCategoryList
}

func (s *GetExtensionResponseBodyExtension) GetExtensionCode() *string {
	return s.ExtensionCode
}

func (s *GetExtensionResponseBodyExtension) GetExtensionDesc() *string {
	return s.ExtensionDesc
}

func (s *GetExtensionResponseBodyExtension) GetExtensionName() *string {
	return s.ExtensionName
}

func (s *GetExtensionResponseBodyExtension) GetHelpDocUrl() *string {
	return s.HelpDocUrl
}

func (s *GetExtensionResponseBodyExtension) GetOptionSetting() *string {
	return s.OptionSetting
}

func (s *GetExtensionResponseBodyExtension) GetParameterSetting() *string {
	return s.ParameterSetting
}

func (s *GetExtensionResponseBodyExtension) GetProjectTesting() *int64 {
	return s.ProjectTesting
}

func (s *GetExtensionResponseBodyExtension) GetStatus() *int32 {
	return s.Status
}

func (s *GetExtensionResponseBodyExtension) SetBindEventList(v []*GetExtensionResponseBodyExtensionBindEventList) *GetExtensionResponseBodyExtension {
	s.BindEventList = v
	return s
}

func (s *GetExtensionResponseBodyExtension) SetDetailUrl(v string) *GetExtensionResponseBodyExtension {
	s.DetailUrl = &v
	return s
}

func (s *GetExtensionResponseBodyExtension) SetEventCategoryList(v []*GetExtensionResponseBodyExtensionEventCategoryList) *GetExtensionResponseBodyExtension {
	s.EventCategoryList = v
	return s
}

func (s *GetExtensionResponseBodyExtension) SetExtensionCode(v string) *GetExtensionResponseBodyExtension {
	s.ExtensionCode = &v
	return s
}

func (s *GetExtensionResponseBodyExtension) SetExtensionDesc(v string) *GetExtensionResponseBodyExtension {
	s.ExtensionDesc = &v
	return s
}

func (s *GetExtensionResponseBodyExtension) SetExtensionName(v string) *GetExtensionResponseBodyExtension {
	s.ExtensionName = &v
	return s
}

func (s *GetExtensionResponseBodyExtension) SetHelpDocUrl(v string) *GetExtensionResponseBodyExtension {
	s.HelpDocUrl = &v
	return s
}

func (s *GetExtensionResponseBodyExtension) SetOptionSetting(v string) *GetExtensionResponseBodyExtension {
	s.OptionSetting = &v
	return s
}

func (s *GetExtensionResponseBodyExtension) SetParameterSetting(v string) *GetExtensionResponseBodyExtension {
	s.ParameterSetting = &v
	return s
}

func (s *GetExtensionResponseBodyExtension) SetProjectTesting(v int64) *GetExtensionResponseBodyExtension {
	s.ProjectTesting = &v
	return s
}

func (s *GetExtensionResponseBodyExtension) SetStatus(v int32) *GetExtensionResponseBodyExtension {
	s.Status = &v
	return s
}

func (s *GetExtensionResponseBodyExtension) Validate() error {
	if s.BindEventList != nil {
		for _, item := range s.BindEventList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.EventCategoryList != nil {
		for _, item := range s.EventCategoryList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetExtensionResponseBodyExtensionBindEventList struct {
	// The code of the extension point event. You can use this value as the EventCode parameter for ListEnabledExtensionsForProject.
	//
	// example:
	//
	// commit-file
	EventCode *string `json:"EventCode,omitempty" xml:"EventCode,omitempty"`
	// The name of the extension point event.
	//
	// example:
	//
	// Pre-submission event for a file
	EventName *string `json:"EventName,omitempty" xml:"EventName,omitempty"`
}

func (s GetExtensionResponseBodyExtensionBindEventList) String() string {
	return dara.Prettify(s)
}

func (s GetExtensionResponseBodyExtensionBindEventList) GoString() string {
	return s.String()
}

func (s *GetExtensionResponseBodyExtensionBindEventList) GetEventCode() *string {
	return s.EventCode
}

func (s *GetExtensionResponseBodyExtensionBindEventList) GetEventName() *string {
	return s.EventName
}

func (s *GetExtensionResponseBodyExtensionBindEventList) SetEventCode(v string) *GetExtensionResponseBodyExtensionBindEventList {
	s.EventCode = &v
	return s
}

func (s *GetExtensionResponseBodyExtensionBindEventList) SetEventName(v string) *GetExtensionResponseBodyExtensionBindEventList {
	s.EventName = &v
	return s
}

func (s *GetExtensionResponseBodyExtensionBindEventList) Validate() error {
	return dara.Validate(s)
}

type GetExtensionResponseBodyExtensionEventCategoryList struct {
	// The code of the event category. A single category can contain multiple extension point events.
	//
	// example:
	//
	// file-change
	CategoryCode *string `json:"CategoryCode,omitempty" xml:"CategoryCode,omitempty"`
	// The name of the event category.
	//
	// example:
	//
	// File change
	CategoryName *string `json:"CategoryName,omitempty" xml:"CategoryName,omitempty"`
}

func (s GetExtensionResponseBodyExtensionEventCategoryList) String() string {
	return dara.Prettify(s)
}

func (s GetExtensionResponseBodyExtensionEventCategoryList) GoString() string {
	return s.String()
}

func (s *GetExtensionResponseBodyExtensionEventCategoryList) GetCategoryCode() *string {
	return s.CategoryCode
}

func (s *GetExtensionResponseBodyExtensionEventCategoryList) GetCategoryName() *string {
	return s.CategoryName
}

func (s *GetExtensionResponseBodyExtensionEventCategoryList) SetCategoryCode(v string) *GetExtensionResponseBodyExtensionEventCategoryList {
	s.CategoryCode = &v
	return s
}

func (s *GetExtensionResponseBodyExtensionEventCategoryList) SetCategoryName(v string) *GetExtensionResponseBodyExtensionEventCategoryList {
	s.CategoryName = &v
	return s
}

func (s *GetExtensionResponseBodyExtensionEventCategoryList) Validate() error {
	return dara.Validate(s)
}
