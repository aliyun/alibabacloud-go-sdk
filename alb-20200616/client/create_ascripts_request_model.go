// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAScriptsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAScripts(v []*CreateAScriptsRequestAScripts) *CreateAScriptsRequest
	GetAScripts() []*CreateAScriptsRequestAScripts
	SetClientToken(v string) *CreateAScriptsRequest
	GetClientToken() *string
	SetDryRun(v bool) *CreateAScriptsRequest
	GetDryRun() *bool
	SetListenerId(v string) *CreateAScriptsRequest
	GetListenerId() *string
}

type CreateAScriptsRequest struct {
	// The list of programmable script information.
	AScripts []*CreateAScriptsRequestAScripts `json:"AScripts,omitempty" xml:"AScripts,omitempty" type:"Repeated"`
	// The client token used to ensure the idempotence of the request.
	//
	// Generate a unique value from your client for each request. ClientToken supports only ASCII characters.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run. Valid values:
	//
	// - **true**: Sends a dry run request. No programmable script is created. The system checks whether the required parameters are specified, the request format is valid, and business limits are met. If the check fails, the corresponding error is returned. If the check passes, the error code `DryRunOperation` is returned.
	//
	// - **false*	- (default): Sends a regular request. If the check passes, an HTTP 2xx status code is returned and the operation is performed.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The listener ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// lsn-6hfq3zs0x04ibn****
	ListenerId *string `json:"ListenerId,omitempty" xml:"ListenerId,omitempty"`
}

func (s CreateAScriptsRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAScriptsRequest) GoString() string {
	return s.String()
}

func (s *CreateAScriptsRequest) GetAScripts() []*CreateAScriptsRequestAScripts {
	return s.AScripts
}

func (s *CreateAScriptsRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateAScriptsRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateAScriptsRequest) GetListenerId() *string {
	return s.ListenerId
}

func (s *CreateAScriptsRequest) SetAScripts(v []*CreateAScriptsRequestAScripts) *CreateAScriptsRequest {
	s.AScripts = v
	return s
}

func (s *CreateAScriptsRequest) SetClientToken(v string) *CreateAScriptsRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateAScriptsRequest) SetDryRun(v bool) *CreateAScriptsRequest {
	s.DryRun = &v
	return s
}

func (s *CreateAScriptsRequest) SetListenerId(v string) *CreateAScriptsRequest {
	s.ListenerId = &v
	return s
}

func (s *CreateAScriptsRequest) Validate() error {
	if s.AScripts != nil {
		for _, item := range s.AScripts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateAScriptsRequestAScripts struct {
	// The name of the programmable script.
	//
	// The name must be 2 to 128 characters in length, and can contain letters, digits, periods (.), underscores (_), hyphens (-), and spaces. It must start with a letter, Chinese character, or digit.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	AScriptName *string `json:"AScriptName,omitempty" xml:"AScriptName,omitempty"`
	// Specifies whether to enable the programmable script. Valid values:
	//
	// - **true**: Enabled.
	//
	// - **false*	- (default): Disabled.
	//
	// example:
	//
	// false
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// Specifies whether to enable the extended attributes of the programmable script. Valid values:
	//
	// - true: Enabled.
	//
	// - false (default): Disabled.
	//
	// example:
	//
	// true
	ExtAttributeEnabled *bool `json:"ExtAttributeEnabled,omitempty" xml:"ExtAttributeEnabled,omitempty"`
	// The extended attributes.
	ExtAttributes []*CreateAScriptsRequestAScriptsExtAttributes `json:"ExtAttributes,omitempty" xml:"ExtAttributes,omitempty" type:"Repeated"`
	// The execution position of the programmable script. Valid values:
	//
	// - RequestHead (default): before request-direction rules are executed.
	//
	// - RequestFoot: after request-direction rules are executed.
	//
	// - ResponseHead: before response-direction rules are executed.
	//
	// example:
	//
	// RequestFoot
	Position *string `json:"Position,omitempty" xml:"Position,omitempty"`
	// The content of the programmable script.
	//
	// This parameter is required.
	//
	// example:
	//
	// if and(match_re($uri, \"^/1.txt$\"), $arg_type) {   rewrite(concat(\"/1.\", $arg_type), \"break\") }
	ScriptContent *string `json:"ScriptContent,omitempty" xml:"ScriptContent,omitempty"`
}

func (s CreateAScriptsRequestAScripts) String() string {
	return dara.Prettify(s)
}

func (s CreateAScriptsRequestAScripts) GoString() string {
	return s.String()
}

func (s *CreateAScriptsRequestAScripts) GetAScriptName() *string {
	return s.AScriptName
}

func (s *CreateAScriptsRequestAScripts) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateAScriptsRequestAScripts) GetExtAttributeEnabled() *bool {
	return s.ExtAttributeEnabled
}

func (s *CreateAScriptsRequestAScripts) GetExtAttributes() []*CreateAScriptsRequestAScriptsExtAttributes {
	return s.ExtAttributes
}

func (s *CreateAScriptsRequestAScripts) GetPosition() *string {
	return s.Position
}

func (s *CreateAScriptsRequestAScripts) GetScriptContent() *string {
	return s.ScriptContent
}

func (s *CreateAScriptsRequestAScripts) SetAScriptName(v string) *CreateAScriptsRequestAScripts {
	s.AScriptName = &v
	return s
}

func (s *CreateAScriptsRequestAScripts) SetEnabled(v bool) *CreateAScriptsRequestAScripts {
	s.Enabled = &v
	return s
}

func (s *CreateAScriptsRequestAScripts) SetExtAttributeEnabled(v bool) *CreateAScriptsRequestAScripts {
	s.ExtAttributeEnabled = &v
	return s
}

func (s *CreateAScriptsRequestAScripts) SetExtAttributes(v []*CreateAScriptsRequestAScriptsExtAttributes) *CreateAScriptsRequestAScripts {
	s.ExtAttributes = v
	return s
}

func (s *CreateAScriptsRequestAScripts) SetPosition(v string) *CreateAScriptsRequestAScripts {
	s.Position = &v
	return s
}

func (s *CreateAScriptsRequestAScripts) SetScriptContent(v string) *CreateAScriptsRequestAScripts {
	s.ScriptContent = &v
	return s
}

func (s *CreateAScriptsRequestAScripts) Validate() error {
	if s.ExtAttributes != nil {
		for _, item := range s.ExtAttributes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateAScriptsRequestAScriptsExtAttributes struct {
	// The attribute key of the AScript script.
	//
	// Valid values: **EsDebug*	- only. When a request carries the _es_dbg parameter and its value matches the key configured here, the corresponding debug response headers are enabled to output rule execution records.
	//
	// example:
	//
	// EsDebug
	AttributeKey *string `json:"AttributeKey,omitempty" xml:"AttributeKey,omitempty"`
	// The attribute value. The value can contain uppercase and lowercase letters and digits, and must be 1 to 128 characters in length.
	//
	// example:
	//
	// test123
	AttributeValue *string `json:"AttributeValue,omitempty" xml:"AttributeValue,omitempty"`
}

func (s CreateAScriptsRequestAScriptsExtAttributes) String() string {
	return dara.Prettify(s)
}

func (s CreateAScriptsRequestAScriptsExtAttributes) GoString() string {
	return s.String()
}

func (s *CreateAScriptsRequestAScriptsExtAttributes) GetAttributeKey() *string {
	return s.AttributeKey
}

func (s *CreateAScriptsRequestAScriptsExtAttributes) GetAttributeValue() *string {
	return s.AttributeValue
}

func (s *CreateAScriptsRequestAScriptsExtAttributes) SetAttributeKey(v string) *CreateAScriptsRequestAScriptsExtAttributes {
	s.AttributeKey = &v
	return s
}

func (s *CreateAScriptsRequestAScriptsExtAttributes) SetAttributeValue(v string) *CreateAScriptsRequestAScriptsExtAttributes {
	s.AttributeValue = &v
	return s
}

func (s *CreateAScriptsRequestAScriptsExtAttributes) Validate() error {
	return dara.Validate(s)
}
