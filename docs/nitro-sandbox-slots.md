# Nitro Sandbox slot accounting (Lendi prototype)

The provider can model `eks.amazonaws.com/nitro-sandbox` before node launch
for an explicitly configured EC2NodeClass. This is not Nitro Enclaves device
plugin accounting and does not alter resources reported by kubelet.

Set `spec.enclaveOptions.enabled: true` on a dedicated EC2NodeClass with a
pinned sandbox-capable AMI. Set the `karpenter.lendi.com.au/nitro-sandbox-slots`
annotation on that NodeClass to a JSON object keyed by exact EC2 instance type.
Values must be integer slot counts between 1 and 896. Measure allocatable
slots for every allowed type using the pinned AMI and node configuration;
remeasure when either changes. Missing entries, invalid maps, and types
without EC2 Enclaves support advertise no slots.

The NodePool template must supply the labels required by the RuntimeClass at
scheduling time, not only at node boot. Keep the runtime's slot overhead and
isolation controls. Validate a real sandbox pod from zero nodes and mixed-size
scale-out, and confirm actual node allocatable capacity matches the model.
Do not use an overlay to override this prototype's measured slot counts.
