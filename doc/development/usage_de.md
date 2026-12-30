# Verwendung

Um einen Debug-Modus zu erstellen, wenden Sie die [CRD-Bibliothek](https://github.com/cloudogu/k8s-debug-mode-cr-lib), den [Operator](https://github.com/cloudogu/k8s-debug-mode-operator) und eine Debug-Mode-Custom-Resource im Cluster an.
Das Format der Custom Resource ist in der [CRD-Bibliothek](https://github.com/cloudogu/k8s-debug-mode-cr-lib/blob/develop/k8s/helm-crd/templates/debugmode-crd.yaml) beschrieben.
Alternativ kann der Debug-Mode über unser Premium-Admin-Dogu gestartet werden.

## Interne Prozesse

### Singleton

Es kann immer nur eine Debug-Mode-CR gleichzeitig aktiv sein. Dies wird durch die folgende Validierung sichergestellt:
// +kubebuilder:validation:XValidation:rule="self.metadata.name == 'name'"

### Reconciliation und Phasen

Die Reconciliation-Schleife verfolgt Änderungen am Log-Level und prüft zuerst, ob der DebugMode aktiv ist, indem sie sicherstellt, dass der `DeactivationTimeStamp` noch nicht überschritten wurde.
Anschließend prüft sie, ob alle Dogus das erforderliche Debug-Log-Level haben.
Danach wartet der Operator in der Phase `WaitForRollback`, bis der `DeactivationTimestamp` überschritten wurde.
Sobald der `DeactivationTimestamp` überschritten wurde, deaktiviert er den Debug-Mode, wechselt in die Phase `Rollback` und verfolgt, ob alle Dogus wieder ihre zuvor gesetzten Log-Level erhalten haben.
Am Ende wechselt er in die Phase `Completed`.

Eine abgeschlossene DebugMode-CR bearbeitet der Operator nicht weiter, solange ihr `deactivateTimestamp` in der Vergangenheit liegt.
Wird der `deactivateTimestamp` auf einen Zeitpunkt in der Zukunft gesetzt, startet der Debug-Mode erneut und speichert die dann gültigen Log-Level neu.
Die CR muss dafür nicht gelöscht werden.

### V2- und V3-Dogus

Wo das Log-Level steht, hängt von der Generation des Dogus ab:

| Generation | Log-Level                                       | Wert im Debug-Mode                       |
|------------|-------------------------------------------------|------------------------------------------|
| V2         | `logging/root` in der Dogu-Config               | `targetLogLevel`                         |
| V3         | `spec.mappedValues.mainLogLevel` in der Dogu-CR | `targetLogLevel`, immer kleingeschrieben |

Ein V3-Dogu wird nur angehoben, wenn sein Deskriptor (`status.descriptor`) `mainLogLevel` in `ConfigurableKeys` nennt.
Andernfalls überspringt der Operator das Dogu und schreibt eine Warnung mit dem Grund ins Log.
Das betrifft auch Dogus ohne oder mit ungültigem Deskriptor, z. B. während der Installation.

Nach dem Ende des Debug-Modes gilt wieder genau der vorherige Wert.
War kein Log-Level gesetzt, wird der Eintrag entfernt, und es gilt der Default des Dogus.
Andere Mapped Values und `spec.values` ändert der Operator nicht.

Änderungen am Log-Level während des Debug-Modes gehen beim Zurücksetzen verloren.
Wird ein Dogu währenddessen von V2 auf V3 migriert, überträgt der Operator den gespeicherten V2-Wert nicht auf das V3-Dogu.

### Status

Die vorherigen Log-Level der Dogus werden in einer ConfigMap gespeichert, für V2-Dogus unter `dogu.<name>` und für V3-Dogus unter `dogu-v3.<name>`.
Ein leerer Wert bedeutet, dass kein Log-Level gesetzt war.
Die ConfigMap wird zur Wiederherstellung der Log-Level benötigt, nachdem die DebugMode-CR die Phase `Rollback` erreicht hat und sich damit im deaktivierenden Zustand befindet.
Sobald die DebugMode-CR die Phase `Completed` erreicht, wird diese ConfigMap gelöscht.
