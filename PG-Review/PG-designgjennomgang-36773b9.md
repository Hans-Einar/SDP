# ProjectGovernance – kritisk designgjennomgang

**23. desember 2026 · Activity 0009 · beslutningsgrunnlag for eier**

**Anbefaling.** Behold arkitekturen. Be om en avgrenset revisjon av C02–C04 før du godkjenner en skrivefør pilot. Behold de sju planlagte implementeringssesjonene. La første demonstrasjon være et ekte, skrivebeskyttet møte mellom Project Leader, SAD og eier, med frakobling og gjenopptakelse. En slik demonstrasjon kan gjennomføres uten å avgjøre pilotens forretningsregler på forhånd.

## Grunnlag og begrensninger

Jeg har lest [oppdraget](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/Start.md) og alle elleve delene i GitHub-revisjon `99813d9656a375af2155df38809455a5b085ae57`. Materialet gjengir lokal utviklingsrevisjon `36773b9`. Jeg har også sammenlignet de fem SDL-kildefilene i førbildet med de åtte i WORK. Vurderingen gjelder dette øyeblikksbildet. Jeg har ikke kjørt Go, SDL-verktøyene eller piloten, kontrollert den lokale ledgeren eller regenerert ZIP-arkivet. Funnene gjelder spesifikasjonen. Eksisterende kode kan allerede dekke deler av dem. Codex bør vise slik dekning før den foreslår ny kode.

| Identitet | Betydning |
| --- | --- |
| `48877a3e-1175-4a45-9092-da157fd48991:00000` | Frosset forslag fra WORK 00004. Sammenligningsgrunnlag, ingen godkjent RELEASE. |
| `29973936-d34d-4751-b15a-66c2d0f64a2b:00005` | WORK som faktisk er vurdert |
| `b4b3a440d1b4d32810b06db049a210567c52ac881eb284199cbb494887722879` | Oppgitt kildedigest for WORK |
| `1ba183dc248a37bcc6fb044c931358b3ef593939f3d74e3c2697665595daf254` | Foreløpig Blueprint for designgjennomgang, uten filtilgang for implementasjon |

Jeg fant 51 unike rader i registeret. Alle 30 opprinnelige PG-A-scenarioer er bevart, sammen med ni PGF-forpliktelser og tolv foreslåtte X-scenarioer. Ansvarlig Session stemmer med veikartet for alle 51. Alle 13 nye SDL-scenarioer er nevnt i de sju gjennomføringsplanene, som inneholder 21 milepæler. Dette gir sporbarhet. Hvorvidt et scenario faktisk avviser feil handling, må vises i kjøring.

## Hva som treffer intensjonen

- **Én beslutningsmyndighet.** [C03](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/04-Architecture.md) lar Session-tjenesten ta beslutningen for CLI, MCP og tidsstyrt kjøring. Behold dette. Bruk programmets operasjoner som en avledet visning og les framdrift fra eksisterende kvitteringer.
- **Tre konkrete resultater.** PG utleder hva som kan gjøres, hva rollen trenger å vite og hva som skal bevises. Agenten kan få en vanlig oppgave på naturlig språk. Maskinen må selv forstå og kontrollere alle bindende vilkår.
- **Empirisk grunnlag for kodeanalyse.** I [C01](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/02-Study.md) fant SCIP begge produksjonskallene. Ved å følge implementasjonsrelasjonen alene ville man likevel bare ha funnet to testimplementasjoner. Den virkelige klienten manglet i nettopp den relasjonen. Bruk kompilatorens typeinformasjon og kontroller den faktiske oppkoblingen av klienten. Det er ikke påvist noen generell hastighetsgevinst.
- **To uavhengige feilprøver.** Behold både direkte databasekall med korrekt resultat og korrekt lagdeling med feil kvittering. De tester forskjellige egenskaper. Krev også en reparert kandidat som består begge kontrollene.
- **Riktig historikk.** [C04](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/06-Model.md) skiller faktisk programvare, tidligere forslag og ønsket modell. Fire gjenbrukte SDL-filer er identiske, System.design legger til tre includes. Modellen er utvidet på samme WORK-linje. Det er rimelig når første RELEASE mangler.

## Hva Blueprint må kunne bevise

Det avgjørende spørsmålet er om en uavhengig leser kan gå fra én godkjent modellendring til én bestemt kodeendring og se hvorfor koden fikk passere. De 676 rapporterte strukturkontrollene gir nyttig intern kontroll. Oppgaven lister endringer fra det samme forslaget som vurderes. En uteglemt forpliktelse kan dermed mangle på begge sider og likevel gi full uttelling. Det står fortsatt fem ukjente i modellbeviset, inkludert kodekobling og to leverandører på hver side. De blokkerer bare de påstandene som trenger akkurat disse bevisene.

**Foreslått gjennomgående eksempel for én lagringsport.** Bruk en liten separat testmodell hvis det virkelige endepunktet ikke finnes i modellen. Skill denne fra den åpne pilotbeslutningen.

| Del | Hva den gjennomgåtte oppgaven må inneholde |
| --- | --- |
| Før og etter | Faktisk modellidentitet, kildegrunnlag, godkjent endring, bevart kvitteringskontrakt og hvilke konsumenter som må fungere |
| Kode | Stabil binding til port, alle nødvendige produksjonsimplementasjoner og oppkoblingssteder, forbrukere, variant og testdobler |
| Omfang | Hva agenten kan lese, hva den kan redigere, hvilke naboer som er beskyttet og når den må stanse |
| Operasjon | IMPLEMENT med referanser til oppgave, rolle, avhengigheter, kontekst, fullmakt og resultatkrav. Selve teksten kan være «Håndter gjentatt registrering gjennom lagringsporten. Bevar opprinnelig kvittering.» |
| Uavhengig kontroll | Beskyttet regel for tillatte avhengigheter, godkjent testprofil med forventet kvittering og én lagring, eksplisitt krav til dekningsgrad |
| Kandidat | Nøyaktig kildegrunnlag, observerte kanter, testutfall, begrensninger og separat vurdering. Hver forpliktelse må ha en konklusjon. |

Forventet oppførsel for motstridende innhold eller en lukket jobb må komme fra eieren. Testeksempelet avgjør ingen av disse spørsmålene.

## Funn som må lukkes før den berørte funksjonen tas i bruk

**B1 · Hvem kan starte hva?** [Forutsetninger](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/07-Session-plans.md#L12), [planansvar](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/08-Roadmap.md#L32), [C05](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/10-Session-details.md#L5), PG-A20/28/29.

- **Feil og konsekvens.** Activity 0009 har planlagt Session 0032, mens PLAN-SDP-0018 har utførelse på pause under 0008. Plan 0034 og 0035 gir heller ingen automatisk gjennomføringsrett. En generell godkjenning av designet kan bli tolket som medlemskap, rett til å endre laboratoriet og rett til å starte en agent. Alternativt stopper alt selv om en ren samtale er mulig.
- **Minste retting.** Vis en konkret tabell for C05, C10 og C11 med dagens eier, foreslått eneste aktive eier, bidrag, nødvendige overganger, berørte bindinger, arbeidsområder og tilbakevei. Foreslå at 0009 får avgrenset gjennomføringsansvar gjennom støttet overgang. Vis gjennomførbart alternativ hvis verktøyet krever overføring til etterfølger. Behold historikken hos 0008. Skill designvedtak, oppstart, laboratorietilgang og publisering.
- **Prøve.** Start med holdt 0008, aktiv 0009 og bare et designvedtak. Ingen utsending. Prøv dobbelt medlemskap og et ukjent, levende forsøk. Begge må stoppe berørt arbeid. Etter gyldig overgang skal én valgt oppgave kunne startes én gang.

**B2 · Nye mål, obligatorisk lederkompetanse og legitimt vedlikehold.** [C02](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/03-Requirements.md#L13), [C04 §1–2](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/05-Design.md#L11), [PG-A19–24](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/11-Original-cases.md#L38), PG-A03/17/26.

- **Feil og konsekvens.** En leder kan tolke «legg også til eksport» som en liten endring fordi forespørselen gjelder samme fil. En allerede gyldig binding kan da brukes på en ny oppgave. Samtidig beskriver den generelle designteksten manglende ferdighet som sperre ved opptak. En for vid regel kan stanse eierens legitime CLI-gjenopptakelse når lederen er frakoblet.
- **Minste retting.** Lag én beslutningstabell for spørsmål, dekket mål, sammenhengende endring, nytt mål og tvil. Knytt reglene til identifiserbar rolle og aktuell operasjon. Vis hvilken versjon av lederinstruksen som ble brukt på hver koordinering, og hvilke kontroller tjenesten utførte. Tidsstyring kan bare utføre en allerede autorisert handling. Ingen automatisk klassifisering som vedlikehold. Ved ny atferd må WORK vurderes på nytt selv om oppgaven kalles feilretting. Blueprint-behov avgjøres separat.
- **Prøve.** Send nytt mål to ganger under aktiv Session. Krev ett nytt sett med kort, Session og plan før tildeling, uten tap av originalen. Prøv manglende, uleselig, inkompatibel og motstridende rutine. Test en statusforespørsel uten skriving, lederfri CLI, gjenoppkobling med gammel instruks og en ren dokumentendring uten modellager.

**B3 · Ingen skriving før riktig kontekst er mottatt.** [C04 §4](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/05-Design.md#L89), [DeliverScopedAssignment](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/SDL/WORK--SessionLifecycle/CompletionScenarios.design#L39), [PageDelivery](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/SDL/WORK--SessionLifecycle/CompletionContracts.design#L192), C05-M1, C08-M2, X06–07.

- **Feil og konsekvens.** Modellen går fra levert side til observert levering og videre framdrift. Teksten krever orientering før redigering. Den synlige kontrakten sier ikke når et skriveverktøy faktisk blir tilgjengelig. En agent kan prøve å endre filen mens kvitteringen er underveis, eller bruke en gammel side etter at rollen er byttet.
- **Minste retting.** La første kontakt være skrivebeskyttet. Kontroller identitet, rolle, forsøk, fullmakt, sideinnhold og en kort orientering før første mutasjon. Bruk eksisterende verktøykontroll eller en isolert arbeidskopi med kontrollert publisering. Beskriv nøyaktig hva verten faktisk kan hindre. Ved krav om null uautoriserte skrivinger må begrensningen håndheves før skriving. En etterkontroll av diffen alene kommer for sent.
- **Prøve.** Forsøk en umiddelbar skriving før kvittering, bytt rolle etter levering, trekk tilbake tilgang mellom to MCP-sider og prøv å skrive utenfor tillatt område. Ingen beskyttet fil skal endres, heller ikke midlertidig. Mål om den ferske agenten kan angi systemets hensikt, berørte endepunkter, beskyttet nabo, stoppvilkår og manglende dekning.

**B4 · Uavhengig grunnlag for obligatoriske kontroller.** [C04 §3](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/05-Design.md#L60), [modellbeviset](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/06-Model.md), [C07](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/10-Session-details.md#L93), X01/X04/X05.

- **Feil og konsekvens.** Dersom utvikleren kan endre både implementasjon og eneste forventede testresultat, kan en feil kvittering godkjennes. Dersom en ny avhengighet aldri blir oppført i oppgaven, kan alle oppførte relasjoner være grønne.
- **Minste retting.** Bind obligatoriske regler, forventede utfall, profiler og godkjente unntak til et gjennomgått grunnlag før første implementasjonsforsøk. La agenten foreslå nye tester, men krev separat kontroll av endringer i fasiten. Sammenhold nødvendig dekning fra kravene med faktisk dekning i modellen og koden. Dokumenter én fullstendig kjede fra krav til bevis. Angi hvordan en manglende binding får status ukjent.
- **Prøve.** Fjern en påkrevd kant eller svekk testen i samme endring som feil kode. Krev avvisning selv med grønn testkjøring. Kjør de to opprinnelige feilene, deretter en gyldig reparasjon. Skill manglende bevis fra påvist brudd.

**B5 · En komplett liste kan likevel overse den virkelige avhengigheten.** [C01](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/02-Study.md), [X02–05](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/03-Requirements.md#L31), [C06](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/10-Session-details.md#L49).

- **Feil og konsekvens.** En Go-type kan oppfylle grensesnittet uten å være den klienten som kobles inn. En ny konsument utenfor den opprinnelige listen kan mangle. En tjeneste kan kalle databasen via en ny hjelpepakke og bestå en regel som bare undersøker direkte kall.
- **Minste retting.** Definer produksjonsrøtter, byggvariant, hvilke pakker som undersøkes, og hva som regnes som implementasjon, faktisk oppkobling og konsument. Angi per regel om direkte kanter er nok, eller om enhver relevant vei må passere en godkjent grense. For første forsøk holder det med en avgrenset pakke- og symbolanalyse. Registrer uavklarte dynamiske veier. En ufullstendig indeks får aldri velge hele mengden som kompilatoren skal sjekke.
- **Prøve.** Behold C01-eksempelet med to kallere og to testdobler. Bytt produksjonskonstruktør, legg til en tredje konsument og en skjult omvei via en hjelper. Behold også en legitim vei via korrekt adapter som må passere. For en uttrykkelig direkte regel skal rapporten vise begrensningen og ikke hevde full arkitekturkontroll.

**B6 · Dobbelt utsending og tapt kvittering.** [C04 §5](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/05-Design.md#L125), [ScheduleOneGrantedAction](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/SDL/WORK--SessionLifecycle/CompletionScenarios.design#L117), PG-A08/11/26/27, X09.

- **Feil og konsekvens.** To forskjellige påkallinger fra CLI og tidsstyring har ulike forespørselsnøkler. Den ene verten starter, men svaret forsvinner før lokal registrering. En ny forespørsel kan få sin egen nøkkel. Gjenbruk av samme nøkkel er bare én del av løsningen. En gammel vert kan også levere et forsinket svar etter at en etterfølger har overtatt.
- **Minste retting.** Skill anrops-ID, logisk handling og fysisk forsøk. Behold én varig reservasjon per logisk handling med rett forsøksgenerasjon. Vis hvor identiteten blir kjent før ekstern effekt. Angi om verten kan gjenfinne eller avvise duplikatet. Ved uavklart utfall skal systemet vente, vise hva som må undersøkes og stanse nytt forsøk. Et gammelt svar bevares som historikk og får aldri flytte en nyere generasjon. Ikke lov én fysisk effekt hos en leverandør uten tilsvarende støtte.
- **Prøve.** Konkurrer med ulike nøkler, bryt før sending, etter reell start og før lokal kvittering. La en gammel vert våkne etter utløpt leie. Forvent én legitim effekt eller synlig uavklart tilstand uten ny utsending. Gjenta på første SAD-spørsmål, før autonom kjøring bygges.

**B7 · Avgrenset gyldighet og atomisk avslutning.** [C04 §6](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/05-Design.md#L163), [PG-A07](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/11-Original-cases.md#L18), PG-A22/23/27/28, X10–11.

- **Feil og konsekvens.** Hele treet endrer identitet ved en urelatert filendring. En for vid regel starter all kontroll på nytt. En for smal regel overser en ny avhengighet. En annen prosess kan dessuten flytte godkjent modellhode mellom siste sjekk og faktisk publisering. En felles ledger-lås under et helt agentoppdrag ville hindre de to uavhengige Master-agentene planen krever.
- **Minste retting.** Behold full manifestkontroll for ulovlige effekter. Angi særskilt hvilke inndata som avgjør om hvert bevis kan gjenbrukes, inkludert hvordan ny dekning oppdages. Gjenbruk krever dokumentert uendret relevant grunnlag og ny binding ved behov. Skill langvarige oppgavekrav fra kortvarig låsing av felles skrivere. Beting faktisk publisering på forventet revisjon og forgjenger. Bekreft observert RELEASE før hel lukking. Ved avbrudd skal resultatet kunne leses tilbake uten ny promotering.
- **Prøve.** Endre en eksplisitt utelatt fil uten å miste gyldige kontroller. Endre så en beskyttet avhengighet og krev ny kontroll. La en konkurrent flytte modellhodet akkurat ved publisering. Avbryt etter vellykket RELEASE før kortoppdatering. Forvent ingen dobbeltutgivelse, ingen falsk lukking og bevaring av restarbeid.

## Forenklinger og avklaringer før senere milepæler

| Referanse | Feil og følge | Minste endring | Avgjørende prøve |
| --- | --- | --- | --- |
| F1 · C04 §4–5, C08-M1, C09-M1 | C08 må binde siden til et program før programkompilatoren er levert. To ulike identiteter kan oppstå. | Definer et versjonert eksempel på én operasjon i C04 med felles testdata. Bruk det i C08. Behold kompilator og én handling per kall i C09. Angi hvilken grunnlagsendring som krever ny kompilering etter SAD-svar eller godkjenning. | Samme gyldige inndata gir samme operative betydning i begge leveranser. Et gammelt program må stoppe etter endret WORK. Test to samtidig kvalifiserte handlinger og entydig valg. |
| F2 · C05, C06 og C08 | En uavklart beslutning i privat pilot eller KB059 kan blokkere en uavhengig teknisk prøve. | Skill C05-M1 fra labskriving. Bruk en godkjent, isolert testoppgave til C06. Behold faktisk eierprøve i C05/C12. | Vis hva som kan gjennomføres når piloten avventer svar, uten å endre laboratoriet eller telle simulering som ekte pilot. |
| F3 · C09-M3, X09 | Vekslende feilmeldinger eller nye tidsstempler kan nullstille telleren og brenne kvote. | Definer framdrift som ny, relevant og verifisert informasjon. Hold totale budsjetter varige gjennom omstart. Skill gyldig venting fra feil. | Kjør A–B–A–B med omstart, identisk endring med nye logger, et gyldig lesesvar og venting på eier. Bare reell framdrift skal telle. |
| F4 · PGF3, PGF8, X01, C12–13 | Ansvarlig milepæl kan bli tolket som ferdigbevis. C05-M1 kan ikke alene bevise to samtidige Sessions og avbrutt promotering. | Behold én ansvarlig. Angi eksplisitt hvilke senere bevis som er nødvendige for å lukke hver sammensatte rad. | Fullfør C05-M1 på papiret og kontroller at PGF3 forblir åpen. C04-modellkontroll alene kan heller ikke oppfylle hele X01. |
| F5 · PGF9, X12 | Lokal gjenopptakelse kan feilaktig bli godkjent som fjernstyring. | Avtal en faktisk fjernprøve eller eksplisitt overføring med mottaker, risiko og vilkår for gjenopptakelse. Behold Hub separat. | Fjernklient leser ventende sak, sender autorisert svar og kobler til igjen. Avvis feil identitet, foreldet grunnlag og duplikat uten ny effekt. Lokal kontroll virker etter frakobling. |
| F6 · C11-M2, PGF6 | Å stoppe trygt ved full lagring beviser ikke langvarig drift. | Fastsett prøvetid og faktiske grenser før testen. Bevar en liten oversikt som kan finne refererte kvitteringer i arkiv og avvise gjentakelser. | Kryss grensen under last, gjenopprett, spill av en gammel operasjon og hent en referert kvittering. Ingen tapt ventende beslutning. |

## Hvordan SDL bør utvikles

I [CompletionContracts.design](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/SDL/WORK--SessionLifecycle/CompletionContracts.design) er alle de 58 nye feltene tekstfelt. Det er akseptabelt for referanser i denne profilen. En verdi som heter «receipt» må kunne slås opp i en typet, versjonert kontrakt med entydig eier. Angi for hvert relevant felt hvor det kan slås opp, hvilket grunnlag det gjelder, og hva som skjer ved manglende eller feil type. Modellens «closed» sier noe om den beskrevne strukturen. Det avgjør ingen runtime-betingelse.

Prioriter tre endringer i eksisterende visninger fremfor et nytt modelleringsspråk.

1. **Oppdrag og tilgang.** Vis eier, leder, SAD og den faktiske agentrollen ved grensene som betyr noe. [LeaderRequestsArchitectInput](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/SDL/WORK--SessionLifecycle/CompletionScenarios.design#L69) ender ved HostActionGateway. Vis sammenhengen mellom varig spørsmål, relevant SAD-svar, eierens endringsønske, ny WORK og riktig vedtak. Skill mottatt side fra adgang til å skrive.
2. **Avbrudd og eierinngrep.** [SchedulerFindsUnknownAttempt](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/SDL/WORK--SessionLifecycle/CompletionScenarios.design#L145) viser meldingene, men ikke utfallsverdiene. Legg en beslutningstabell ved siden av for aktiv, sikkert avsluttet, sikkert ikke startet og ukjent. Vis hvordan avbrudd eller tilbaketrukket rettighet håndteres mens et svar er på vei.
3. **Uavhengig verifisering og lukking.** Vis hvem som produserer de betrodde rapportene, hvem som kan godkjenne, når CANDIDATE fryses og hva som skjer ved konflikt eller avbrudd etter RELEASE. Vis eksplisitt at én ferdig Session kan etterlate et delt kort åpent.

Vis endrede interaksjoner i SDL der profilen gir støtte. Behold verdiregler, samtidighet, tidsgrenser, autorisering og feilinjeksjon i tjenestekontrakter og tester. En ny versjon av WORK krever ny kontroll, regenererte visninger og Blueprint samt vurdering av berørte godkjenninger.

## Anbefalt gjennomføring

| Session | Første selvstendige bevis | Avgrensning |
| --- | --- | --- |
| 0032 · C05 | Ekte spørsmål til SAD, frakobling, samme svar tilbake til eier, avvisning uten oppstart | Flytt minste opptaks- og gjenopprettingsprøve hit. Labendring får egen beslutning. |
| 0033 · C06 | Korrekt Go-oppkobling selv når indekskanten mangler | Kompilator først. Behold TypeScript som portabilitetsprøve. |
| 0034 · C07 | To ulike avvisninger og én gyldig reparasjon | Bruk samme avgrensede eksempel som C06. |
| 0035 · C08 | En Worker kan forklare systemet, oppgaven og grensene før skriving | Deretter alle fem roller, detaljer ved behov og sammenligning. |
| 0036 · C09 | Samme operasjon gir riktig neste handling via CLI, MCP og tidsstyring | Skill programvalidering fra vertsstart. Ingen ny kø eller parallell tilstandsmaskin. |
| 0037 · C10 | To lovlige oppdrag, én konflikt, styrt overføring | Samle den brede samtidighetsprøven her etter tidlige minimumskontroller. |
| 0038 · C11 | Uavklart vert, avbrutt modellpromotering og faktisk arkivgjenoppretting | Behold den fulle feilmatrisen og langtidsprøven. |

C12 må samle bevis på én identifisert PG-versjon, inkludert reell uavhengig produktgjennomgang. C13 må dokumentere at eieren selv forstår endringen, kan svare, gripe inn, gjenoppta og avgjøre resultatet. C12 og C13 er fremdeles betingede. Godkjenning av en laboppgave teller ikke som godkjenning av PG.

## Valg jeg anbefaler at eieren tar

| Tidspunkt | Forslag til beslutning |
| --- | --- |
| Før C05 | Velg avgrenset ansvar for 0009 og avklar den holdte planens bidrag. Be om revidert grunnlag. Første operative omfang kan begrenses til skrivebeskyttet dialog. |
| Før kodeanalyse | Start med én låst Linux/amd64 Go-profil med eksplisitt CGO, byggflagg, genererte filer og lokale overstyringer. Skill test og produksjon. Obligatorisk ukjent dekning stopper berørt handling. Bestem hvilke avhengigheter som må bevises videre enn direkte kall. |
| Før C08 | Velg smal kildekontekst separat fra KB050 og øvrige KB059. Behold runtime-sporing og simulering på vent. Prøv tre sammenlignbare repetisjoner per valgt oppgave og rolle. Ingen tapte obligatoriske hensyn. Velg kostnadsgrense etter måling. |
| Før C09/C11 | Velg tillatte ubetjente handlinger og totale grenser for tid, forsøk, ressurser, lagring og gjenoppretting. 32 operasjoner, 64 KiB og to like utfall er prøveverdier. La aldri en tidsstyrt jobb utvide fullmakter eller overta et eiervedtak. |
| Før pilot og avslutning | Avklar identitetsgjenbruk, lukket jobb og omstart separat i piloten. Velg fjernprøve eller åpen overføring. Krev uavhengig PG-gjennomgang og eget sluttvedtak. |

## Kilder

[Mandat](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/01-Mandate.md) · [Studie](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/02-Study.md) · [Krav](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/03-Requirements.md) · [Arkitektur](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/04-Architecture.md) · [Detaljdesign](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/05-Design.md) · [Modellbevis](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/06-Model.md) · [Session-planer](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/07-Session-plans.md) · [Veikart](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/08-Roadmap.md) · [Akseptanseregister](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/09-Acceptance.md) · [Milepæler](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/10-Session-details.md) · [Opprinnelig akseptansekontrakt](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/11-Original-cases.md)

[Førmodell](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/SDL/PROPOSAL--BeforeCompletion--8991/System.design) · [WORK](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/SDL/WORK--SessionLifecycle/System.design) · [Ansvar](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/SDL/WORK--SessionLifecycle/Completion.design) · [Kontrakter](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/SDL/WORK--SessionLifecycle/CompletionContracts.design) · [Scenarioer](https://github.com/Hans-Einar/SDP/blob/99813d9656a375af2155df38809455a5b085ae57/PG-Review/SDL/WORK--SessionLifecycle/CompletionScenarios.design)
