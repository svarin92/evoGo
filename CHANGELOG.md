# CHANGELOG — evoGo

## v1.4.8 (15 décembre 2026) — WithTemplate : l'anticorps pluriel

### ge
- `SearchConfig.templateOverride` et option `WithTemplate(f TemplateFunc)` : l'hôte REMPLACE le template intégré du rung de réparation `ncrna` — il ne le débranche jamais (l'option `WithoutTemplate` a été refusée : amputer la cascade pour sauver un régime n'est pas une option ; observé sur le pilote vocable : zéro `ncrna`, 200 × « no organism »).
- `WithTemplate(nil)` est ignoré : le template intégré s'applique (garde explicite, pas de repli silencieux).
- `templateFunc = cfg.templateOverride` si non `nil` (construction de la configuration) ; la garde `cfg.Template != nil` dans `Step` est conservée comme défense — le rung `ncrna` reste VIVANT dans tous les cas, seule sa direction devient remplaçable.
- Aucun autre changement de comportement : la cascade immunitaire (`ncrna`, lymphocytes, enzymes, immunité acquise) est inchangée.

### Motivation (pilote vocable, paliers 2/2bis/3 d'`evoCell`)
- Le template intégré (la forme de la cible) constitue une fuite d'intention vers UN optimum qu'un régime multimodal peut refuser d'attester (observé : pool piégé autour de 0,85 dans le bassin de la cible pendant 41 générations).
- L'anticorps pluriel côté hôte (un `TemplateFunc` par individu malade : le mot réel le plus proche du monde) garde le rung vivant tout en rendant sa direction multimodale — les réparations suivent le monde, jamais l'intention.

## v1.4.7 (13 décembre 2026) — Fragments cellulaires et silence console

### Contrats (interfaces)
- `ZoneFragments` : connaissance d'une zone grammaticale scindée selon sa PROMESSE — `Healthy` (profil exporté, « seq@class|… »), `Toxic` (motifs retirés par la mémoire de toxicité du module hybride), `Support`.
- `ICellularFragmentSource` : contrat de LECTURE optionnel porté par le hook d'hybridation (`CellularFragments() []ZoneFragments`). Le module hybride l'implémente, l'hôte ne l'importe jamais.
- `ICellularFragmentRenderer` : contrat miroir optionnel du renderer (`PrintCellularFragments`). Le renderer console reste silencieux par conception : le pool CSV et l'interface web portent cette connaissance.

### ge
- `StepConfig` gagne un champ `Hook IHybridizationHook` (référence partagée avec celle du génomiseur, sûre vis-à-vis de `nil`), propagé depuis le `SearchConfig` de `SearchLoop`.
- Point d'assertion unique dans `Step` : après le rapport immunitaire, la publication des fragments ne se fait que si le hook expose `ICellularFragmentSource` ET le renderer `ICellularFragmentRenderer` — en l'absence de l'un ou de l'autre : silence explicite, aucun repli, aucun changement de comportement.

### controller (silence console)
- Traces `CorrectByAcquiredProfile` commentées (conservées à l'identique pour réactivation rapide lors d'un run de validation) : `repair KEPT`, `targeted repair KEPT`, `targeted repair declined`, `none strictly improved`.
- Trace `RebuildGenome: ROUNDTRIP DRIFT` (bornée à 3) commentée de la même manière. La porte de fitness sur le repli de rebuild reste le garde opérationnel ; `roundtripDriftLogs` est conservé pour le bloc restauré.
- Seuls restent actifs les logs d'erreur véritables (rebuild, régénération, échec d'évaluation) et les exports DOT.

### webui
- `FragmentsPayload` / `FragmentRow` (événement SSE `fragments`), sains et toxiques par zone, avec le support.
- Relecture : les événements `fragments` sont archivés dans l'historique du hub et rejoués par le curseur de relecture, comme les autres panneaux.
- Panneau « Fragments cellulaires par zone grammaticale » dans la carte du chemin grammatical du meilleur phénotype, APRÈS le génome du meilleur individu : pastilles violettes (`#8b5cf6`) pour les motifs sains exportés, pastilles rouges barrées (`#ef4444`) pour les motifs toxiques (promesse de réparation révoquée), légende incluse.
- Compteur d'immunité acquise distinct (v1.4.6, vague violette) confirmé sur l'ensemble de la chaîne.

## v1.4.6 (12 décembre 2026) — Fidélité roundtrip : décodage fonction pure
- Décodage = FONCTION PURE : l'hybride stochastique (1 % / 69 % / 30 %) est retiré de `GenerateWithDynamicRules` (archivé dans `Generate`, sans appelant).
- `slotTrace` enregistrée dans `GenerateWithDynamicRules` (correspondance 1:1 avec l'historique).
- Snapshot et fusion de `dynamicRules` à l'encodage et au décodage sans effet de bord sur la pile (`defer`).
- Garde anti-régression : dérives (*drifts*) roundtrip bornées à 3, `describeHistory` supprimé, trace « candidate evaluated as » supprimée.

## v1.4.5 — Snapshots `dynamicRules`
## v1.4.4 — Réparation site-spécifique (`tryTargetedCodonEdit`, au plus 3 différences)
## v1.4.3 — Garde de fidélité roundtrip
## v1.4.2 — `slotTrace` (registre des lectures)
## v1.4.1 — `IAcquiredImmunityReporter` (rétroaction d'immunité acquise)
## v1.4.0 — `IAcquiredProfileSource` (profils émergents consolidés)