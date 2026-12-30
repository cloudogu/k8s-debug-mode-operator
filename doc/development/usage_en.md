# Usage

To create a debug mode apply the [crd lib](https://github.com/cloudogu/k8s-debug-mode-cr-lib), [operator](https://github.com/cloudogu/k8s-debug-mode-operator) and a debug mode custom resource in the cluster.
See [crd lib](https://github.com/cloudogu/k8s-debug-mode-cr-lib/blob/develop/k8s/helm-crd/templates/debugmode-crd.yaml) for the custom resource format. 
Alternatively the debug-mode can be started through our premium admin dogu.

## Internal processes

### Singleton

There always will be only one debug-mode-cr active at a time, this has been done through the usage of the following
validation: // +kubebuilder:validation:XValidation:rule="self.metadata.name == 'name'"

### Reconciliation and Phases

The Reconciliation Loop tracks log level changes and 
first checks that the DebugMode is active by checking that the DeactivationTimeStamp has not passed yet. 
After which it checks that all Dogus have the required debug log level.
Then the Operator waits in 'WaitForRollback' Phase until the  DeactivationTimestamp has been passed. 
Once the DecativationTimestamp has passed it deactivates the Debug-Mode and switch into the 'Rollback' Phase
and keeps track that all Dogus have their previously set log levels back. 
At the end it then moves into the 'Completed' Phase.

The operator does not process a completed DebugMode-CR any further as long as its `deactivateTimestamp` is in the past.
If the `deactivateTimestamp` is set to a time in the future, the debug mode starts again and stores the log levels that apply at that time.
The CR does not have to be deleted for this.

### V2 and V3 dogus

Where the log level is configured depends on the generation of the dogu:

| Generation | Log level                                             | Value in debug mode                    |
|------------|-------------------------------------------------------|----------------------------------------|
| V2         | `logging/root` in the dogu config                     | `targetLogLevel`                       |
| V3         | `spec.mappedValues.mainLogLevel` in the dogu resource | `targetLogLevel`, always in lower case |

The log level of a V3 dogu is only raised if its descriptor (`status.descriptor`) names `mainLogLevel` in `ConfigurableKeys`.
Otherwise, the operator skips the dogu and logs a warning with the reason.
This also applies to dogus with a missing or invalid descriptor, e.g. during the installation.

After the debug mode has ended, exactly the previous value applies again.
If no log level was set, the entry is removed and the default of the dogu applies.
The operator does not change other mapped values or `spec.values`.

Changes to the log level during the debug mode are lost when it is reset.
If a dogu is migrated from V2 to V3 in the meantime, the operator does not transfer the stored V2 value to the V3 dogu.

### State

Previous log levels of the dogus are stored inside a ConfigMap, for V2 dogus as `dogu.<name>` and for V3 dogus as `dogu-v3.<name>`.
An empty value means that no log level was set.
The ConfigMap is required for restoration of the log levels, which is after the DebugMode-CR
reaches the Phase 'Rollback' and thus is in its deactivating state.
Once the DebugMode-CR reaches the Phase: 'Completed' this ConfigMap will be deleted.