# CHANGELOG — evoGo

## v1.4.7 (13 décembre 2026) — Fragments cellulaires et silence console

### Contrats (interfaces)
- `ZoneFragments` : connaissance d'une zone grammaticale scindée par sa PROMESSE —
  `Healthy` (profil exporté, « seq@class|… »), `Toxic` (motifs retirés par la mémoire
  de toxicité du module hybride), `Support`.
- `ICellularFragmentSource` : contrat de LECTURE optionnel porté par le hook
  d'hybridation (`CellularFragments() []ZoneFragments`). Le module hybride
  l'implémente, l'hôte ne l'importe jamais.
- `ICellularFragmentRenderer` : contrat miroir optionnel du renderer
  (`PrintCellularFragments`). Le renderer console reste silencieux par design :
  le pool CSV et le web UI portent cette connaissance.

### ge
- `StepConfig` gagne un champ `Hook IHybridizationHook` (référence partagée avec
  celle du genomizer, nil-safe), propagé depuis le `SearchConfig` de `SearchLoop`.
- Point d'assertion unique dans `Step` : après le rapport immunitaire, la
  publication des fragments ne se fait que si le hook expose
  `ICellularFragmentSource` ET le renderer `ICellularFragmentRenderer` —
  absence d'un côté : silence honnête, aucun repli, aucun changement de
  comportement.

### controller (silence console)
- Traces `CorrectByAcquiredProfile` commentées (conservées verbatim pour
  réactivation rapide en run de validation) : `repair KEPT`,
  `targeted repair KEPT`, `targeted repair declined`, `none strictly improved`.
- Trace `RebuildGenome: ROUNDTRIP DRIFT` (bornée à 3) commentée pareillement.
  La porte fitness sur le fallback de rebuild reste le garde opérationnel ;
  `roundtripDriftLogs` reste pour le bloc restauré.
- Restent actifs uniquement les logs d'erreur véritables (rebuild/régénération/
  échec d'évaluation) et les exports DOT.

### webui
- `FragmentsPayload` / `FragmentRow` (évènement SSE `fragments`), sains et
  toxiques par zone, avec le support.
- Relecture : les évènements `fragments` sont archivés dans l'historique du hub
  et rejoués par le slider de relecture, comme les autres panneaux.
- Panneau « Fragments cellulaires par zone grammaticale » dans la carte du
  chemin grammatical du meilleur phénotype, APRÈS le génome du meilleur
  individu : badges violets (#8b5cf6) pour les motifs sains exportés, badges
  rouges barrés (#ef4444) pour les motifs toxiques (promesse de réparation
  révoquée), légende incluse.
- Compteur d'immunité acquise distinct (v1.4.6, vague violette) confirmé sur
  la chaîne complète.

## v1.4.6 (12 décembre 2026) — Fidélité roundtrip : décodage fonction pure
- Décodage = FONCTION PURE : l'hybride stochastique (1%/69%/30%) retiré de
  `GenerateWithDynamicRules` (archivé dans `Generate`, sans appelant).
- `slotTrace` enregistrée dans `GenerateWithDynamicRules` (1:1 avec l'historique).
- Snapshot/merge de `dynamicRules` à l'encodage + décodage sans effet de bord
  sur la pile (`defer`).
- Garde anti-régression : drifts roundtrip bornés (3), `describeHistory`
  supprimé, trace « candidate evaluated as » supprimée.

## v1.4.5 — Snapshots dynamicRules
## v1.4.4 — Réparation site-spécifique (tryTargetedCodonEdit, ≤3 diffs)
## v1.4.3 — Garde de fidélité roundtrip
## v1.4.2 — slotTrace (registre des lectures)
## v1.4.1 — IAcquiredImmunityReporter (feedback acquired immunity)
## v1.4.0 — IAcquiredProfileSource (profils émergents consolidés)
