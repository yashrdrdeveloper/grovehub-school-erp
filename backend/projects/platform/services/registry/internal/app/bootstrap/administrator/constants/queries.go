package constants

const (
	LockWorkloadTable  = "LOCK TABLE registry.workloads IN SHARE ROW EXCLUSIVE MODE"
	WorkloadTable      = "registry.workloads"
	WorkloadKeyTable   = "registry.workload_keys"
	WorkloadGrantTable = "registry.workload_grants"
)
