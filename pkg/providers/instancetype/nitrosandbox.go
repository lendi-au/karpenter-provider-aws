/*
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package instancetype

import (
	"encoding/json"

	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

const (
	nitroSandboxSlotsAnnotation = "karpenter.lendi.com.au/nitro-sandbox-slots"
	nitroSandboxResource        = "eks.amazonaws.com/nitro-sandbox"
	maxNitroSandboxSlots        = 896
)

func nitroSandboxCacheKey(nodeClass NodeClass) string {
	if options := nodeClass.EnclaveOptions(); options != nil && options.Enabled {
		return "/nitro-sandbox-slots=" + nodeClass.GetAnnotations()[nitroSandboxSlotsAnnotation]
	}
	return ""
}

// nitroSandboxSlots models only explicitly configured instance types. The
// operator must measure allocatable slots on the exact AMI and instance type;
// EC2 Enclaves support alone doesn't imply the AMI runs the sandbox runtime.
func nitroSandboxSlots(nodeClass NodeClass, info ec2types.InstanceTypeInfo) int64 {
	if options := nodeClass.EnclaveOptions(); options == nil || !options.Enabled ||
		info.NitroEnclavesSupport != ec2types.NitroEnclavesSupportSupported {
		return 0
	}
	var slots map[string]int64
	if err := json.Unmarshal([]byte(nodeClass.GetAnnotations()[nitroSandboxSlotsAnnotation]), &slots); err != nil {
		return 0
	}
	for _, count := range slots {
		if count <= 0 || count > maxNitroSandboxSlots {
			return 0
		}
	}
	return slots[string(info.InstanceType)]
}
