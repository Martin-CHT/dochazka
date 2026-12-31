# Docházka 2.4.0

## Přechod z 2.2

1. Na každém zařízení exportuj JSON a dokonči rozpracované úpravy. Poznamenej si adresu služby a místo, kde máš uložený párovací kód. Přenosná záloha kód neobsahuje.
2. Pokud používáš Google Sheets, udělej kopii tabulky. Zkontroluj, že sloupec H listu Dochazka_sync je volný. V editoru Apps Script nahraď Code.gs a aktualizuj **stávající** nasazení přes Spravovat nasazení → Upravit → Nová verze. URL a párovací kód zůstanou stejné. Sloupec H je od této verze vyhrazen pro pořadí změn. Neupravuj ručně datové řádky, změny prováděj z klienta.
3. Aktualizuj klienty na všech zařízeních. Starší GAS vrací celý seznam a nepodporuje sdílení historie pravidel. Při prvním přenosu nová služba odešle vše, potom změny, potvrzené dny a konflikty. Nová služba stále obslouží staršího klienta v režimu plného přenosu. Automatická synchronizace opakuje neúspěšné přenosy s rostoucí prodlevou.
4. Windows aktualizuj přepsáním ukončeného EXE ve stejné složce. Od verze 2.4 se další stažená a ověřená aktualizace při řádném ukončení pokusí vyměnit EXE a zachová předchozí verzi. Pokud systém výměnu odmítne, zůstane připravený Dochazka-next.exe.
5. Na Androidu po instalaci otevři aplikaci a zapni automatickou synchronizaci. Při odlišném podpisu původní aplikaci neodinstalovávej bez ověřené zálohy. Pokud launcher zachoval starý widget, odeber ho a přidej znovu.

## Každodenní práce

- Na větším widgetu Androidu **Přestávka** ukončí aktuální interval bez časové korekce. **Návrat** otevře další bez korekce. Mezera se zohlední při odpočtu oběda. **Vrátit** je dostupné pro poslední nezměněný zápis z widgetu. Značka ↑ udává počet neodeslaných nebo konfliktních dnů. V nastavení vybereš zobrazené údaje, motiv a neprůhlednost pozadí.
- Zápis zůstává místní, dokud ho Google nepotvrdí. Android plánuje přenos po změně i periodicky s podmínkou připojení. Termín určuje systém podle dostupnosti sítě a omezení baterie. Konflikty vyřeš v editoru.
- Windows používá při zavřeném okně lokální zápis z ikony a widgetu. S otevřeným oknem předává příkazy postupně. Propojení s Google Sheets zajišťuje otevřená aplikace. Při aktivním PINu je nutné odemknutí.
- Datum účinnosti u pracovních pravidel odděluje starší fond, rozpis dní, svátky, časové korekce, přestávky a zaokrouhlení. Zpětná změna nahradí období od vybraného dne. **Uzavřít měsíc** chrání záznamy místně na daném zařízení. Odlišný cloudový záznam se zobrazí jako konflikt.
- V přehledu zadej cílové měsíční saldo po dnešku, například +2:30. Doporučení počítá s nastavenou korekcí odchodu. Roční statistiky zobrazují vývoj salda, kladné denní rozdíly, kontrolu neuzavřených dnů a předpokládaný převod dovolené po odečtení plánovaných dnů. Excel má záhlaví, filtr a barevné rozlišení svátků, absencí a víkendů.
- Při selhání zápisu se klient vrací k poslednímu potvrzenému stavu. Při nečitelných datech nabídne dostupnou platnou zálohu, poškozený obsah uchová odděleně a vypne automatické odesílání do kontroly dat. Před obnovou JSON zobrazí seznam přidaných, upravených a mazaných dnů.

## Stálý podpis Androidu

Pokud již máš původní soukromý klíč, použij jej v GitHub Secrets. Pro novou podpisovou identitu lze jednorázově spustit [Nastavit-podpis.ps1](Nastavit-podpis.ps1) na Windows s JDK 17 nebo novějším, příkazem keytool v PATH a GitHub CLI přihlášeným přes gh auth login pod účtem Martin-CHT s oprávněním ke správě Secrets a Actions. Nejprve si skript přečti. V PowerShellu v jeho složce spusť `.\Nastavit-podpis.ps1`.

Skript ověří účet, vytvoří nový PKCS12 klíč v profilu uživatele mimo repozitář a vloží čtyři tajné hodnoty do GitHub Actions. Po uložení spustí nové sestavení. Uchovej také samostatnou šifrovanou zálohu klíče mimo počítač. Heslo v souboru DPAPI je svázáno s aktuálním profilem Windows. Nový klíč nenahradí původní podpis starého testovacího APK. Sestavení bez nastaveného klíče zůstává označené Dochazka-test.apk.

## Vývoj

Upravuj soubory v `src/`. Spusť `python build_js.py` pro sestavení `app.js` a poté `python generate_assets.py`, všechny skripty `node tests*.js` jednotlivě, `go test ./...`, `python make_icon.py` a `python make_html.py`. Pro Android zkopíruj výsledné Dochazka.html do android/app/src/main/assets/index.html. GitHub Actions provádí tyto kroky automaticky.


## Starší poznámky k vydání 2.2.1

Osobní evidence pracovní docházky pro Windows, Android a web.

## Aktualizace a první zkouška

- Před instalací nové verze exportujte zálohu JSON na všech používaných zařízeních.
- Windows: ukončete Docházku včetně tray ikony, nahraďte pouze EXE. Zachovejte dochazka-data.json a zálohy vedle EXE.
- Android: nainstalujte APK jako aktualizaci. **Pokud Android hlásí jiný podpis, neodinstalovávejte původní aplikaci.** Testovací APK z GitHub Actions nemusí mít stejný podpis. Pro trvalé aktualizace použijte stabilní soukromý podpisový klíč v GitHub Secrets. Nikdy jej nedávejte do repozitáře.
- HTML a PWA: stáhněte HTML nebo použijte Pages. HTML lokálně používá úložiště prohlížeče, zálohujte před změnou umístění.
- GAS: nahraďte kód v existující tabulce, uložte, zvolte Nasadit > Spravovat nasazení > Upravit > Nová verze. Neměňte URL, SYNC_TOKEN ani tabulku. Aktualizujte všechny klienty na 2.2; staré klienty nepoužívejte k úpravám nových záznamů.
- Automatická synchronizace je tichá a neblokující; konflikty různých polí se slučují, kolize stejných polí se řeší ručně. V Nastavení je historie přenosů. Při prvním sdílení pravidel použijte na hlavním zařízení Odeslat místní pravidla, na druhém Převzít cloudová pravidla a na obou zaškrtněte Synchronizovat pracovní pravidla a uložte. PIN, vzhled, biometrie, párovací kód ani Wi-Fi se nesdílejí.
- Oběd: prázdné pole = automaticky; 0 = bez dodatečného odpočtu oběda; jiná hodnota = celková délka oběda, od níž se odečtou zaznamenané mezery. Další nezaznamenané přestávky uvádějte samostatně. Dřívější ruční údaj zůstává zachován.
- Dovolená: v ročních statistikách nastavte nárok pro každý rok, počáteční převod a rok převodu. Nevyčerpané minuty se přenesou. Plánované dny se vykazují odděleně.
- Windows widget: vzhled a vybrané údaje v Nastavení, poloha se ukládá při přemístění nebo zavření. Ikona ukazuje vybranou metriku. PIN lze doplnit Windows Hello přes podporovaný platformní WebAuthn na localhost; Android má systémovou biometrii. Zámek rozhraní nešifruje data.
- Aktualizace: dostupné ověřené soubory se stáhnou se zálohou po potvrzení. Windows uloží Dochazka-next.exe; ukončete původní proces a soubor ručně nahraďte. Android použije systémový instalační postup. Pokud není k dispozici SHA-256 v metadatech vydání, použijte ruční stažení z Releases.
- Pages: v Settings > Pages > Source vyberte GitHub Actions. Workflow se nasazuje až po úspěšném sestavení. Pokud Pages není aktivní, vypíše důvod a skutečné nasazení přeskočí.

## Sestavení

GitHub Actions provádí kontrolu JavaScriptu a GAS, sestaví Windows EXE, HTML a Android APK. Po úspěchu obou sestavení na hlavní větvi publikuje testovací vydání s přímými soubory a SHA256SUMS.txt. Testovací build není potvrzením funkčnosti na fyzickém zařízení.

Další funkce a původní pokyny z verze 2.1:

# Docházka 2.1.0 – kandidát k uživatelskému ověření

Osobní evidence docházky pro Windows, Android a web. České rozhraní, místní data, volitelný Google Apps Script (GAS) a synchronizace Google Sheets. Výchozí denní fond 480 min, přestávka 30 min, korekce příchodu −5 a odchodu +5 min.

## Windows

1. Ukonči původní aplikaci. Zálohuj `dochazka-data.json` a případně `.bak`.
2. Rozbal nový Windows ZIP do vlastní zapisovatelné složky (ne `Program Files`). Při migraci vlož zkopírovaný datový soubor do téže složky jako `Dochazka.exe`. Nová aplikace čte původní strukturu dat.
3. Spusť `Dochazka.exe`. Hlavní editor běží jako samostatné okno Edge. Nativní ikona vedle hodin a plovoucí okno jsou součástí EXE, nikoli doplněk prohlížeče. Pokud je ikona skrytá, otevři šipku vedle hodin a přetáhni ikonu na viditelné místo.
4. Klik na ikonu vedle hodin otevře stavové okno, pravý klik zobrazí nabídku. Pravým klikem na EXE v Průzkumníku nebo viditelné stavové okno na panelu lze zkusit připnutí na hlavní panel (záleží na verzi Windows a firemních zásadách). Další spuštění stejného EXE aktivuje existující stavové okno. Samostatná aplikace používá jednu instanci místního serveru.
5. Ve stavovém okně se lokální hodnoty přepočítávají každou sekundu (čas v minutách). Tlačítko Příchod/Odchod předá akci editoru, který ji uloží a synchronizuje. Pokud editor neběží, otevře se. Při zavření editoru stále běží místní server a tray; synchronizace s cloudem a oznámení z editoru ovšem vyžadují otevřené hlavní okno. Otevření z tray obnoví přístup k těmto funkcím. V této verzi není samostatný plnohodnotný WebView2 host ani přímý zásah do systémového panelu.
6. Výchozí globální zkratky: Ctrl+Alt+F9 příchod, Ctrl+Alt+F10 odchod, Ctrl+Alt+F11 stavové okno. Nastavení lze změnit a projeví se po restartu. Windows může některé zkratky odmítnout, pokud je používá jiný program. V nabídce tray je přepnutí autostartu v HKCU Run.
7. Aplikaci ukonči tlačítkem Ukončit nebo nabídkou tray; samotné zavření okna editoru nezastaví server.

EXE není digitálně podepsané. Při aktualizaci zachovej vlastní datový soubor, nikdy jej nenahrávej na GitHub. Automatická místní záloha: `.bak` a složka `zalohy` (až 14 denních snímků plného stavu včetně soukromých nastavení). Snímky lze ručně obnovit po ukončení aplikace přejmenováním vybrané kopie na `dochazka-data.json`. V prohlížeči jsou navíc dostupné denní zálohy přes Nastavení – Historické zálohy.

## HTML a web

`Dochazka.html` je samostatný soubor (včetně loga, CSS, JS a GAS). Otevři jej ve stejném prohlížeči ze stejné cesty. Data jsou v místním úložišti prohlížeče, nikoli vedle HTML. Před změnou zařízení/cesty vyexportuj JSON. Pokud je původní HTML na jiné cestě/originu, nový soubor jeho data automaticky nevidí; použij JSON nebo GAS. Webová verze má manifest a service worker pro PWA a offline start po prvním úspěšném načtení.

Přímou synchronizaci s GAS může blokovat CORS nebo firemní zásady prohlížeče. Windows a Android používají nativní HTTPS zprostředkování.

## Android

Projekt `android/` vyžaduje JDK 17, Android SDK 35 a Gradle 8.9. Verze min. Android 8 (API 26). V Android Studio otevři složku `android`, nebo použij GitHub Actions podle návodu níže. Součástí projektu jsou widgety 2×2, 4×2 a 4×4. Přidání: dlouze podrž plochu telefonu → Widgety → Docházka → vybrat velikost.

- Po instalaci otevři Docházku a nastav pravidla. Pak tlačítka **Příchod** a **Odchod** ukládají do místní evidence na pozadí. Klepnutím na plochu mimo tlačítko otevřeš přehled. Se zapnutým PINem je nutné otevřít a odemknout aplikaci.
- Zápis potvrzuje krátká zpráva s časem po korekci. Zkontroluj také změnu tlačítka. Při chybě zápisu, rozpracované úpravě nebo konfliktu zkontroluj záznam v aplikaci. Poslední zápis můžeš vrátit.
- **Odchod** u směny otevřené včera současně potvrzuje rozdělení přes půlnoc. Starší neuzavřené směny oprav ručně. Po změně dne jsou včerejší hodnoty skryté až do nového zápisu nebo obnovení z aplikace.
- Widget se po zápisu přepočítá. Mezi zápisy jej obnovuje Android, obvykle nejdříve po 30 minutách. Pokud aplikace neběžela, automatická synchronizace s Google Sheets proběhne při příštím spuštění se zapnutou synchronizací a připojením k síti.
- Rozložení se přizpůsobuje dostupnému prostoru. V nejmenší velikosti se zobrazuje stav, odpracovaný čas, ukazatel fondu a tlačítko. Roztažením zobrazíš další údaje.

Oznámení a detekce Wi-Fi fungují při běhu aplikace, ne jako nepřetržitý Android foreground service. Android může vyžadovat povolení oznámení, přesné polohy a zapnuté služby polohy kvůli SSID. Prohlížeče název sítě neposkytují.

Původní technické Android applicationId a lokální WebView origin zůstávají kvůli případné migraci existující instalace. Uživatelský název a logo jsou nové. Podpis APK musí zůstat stejný pro aktualizace bez odinstalace.

## GAS – aktualizace stávající tabulky

Záložka Návod a GAS obsahuje kompletní kód a postup. Nové typy dne vyžadují nový `Code.gs`. Původní tabulka `Dochazka_sync` a token zůstávají kompatibilní. V existujícím Apps Scriptu nahraď kód novým, ulož, vyber Nasadit → Spravovat nasazení → Upravit → Nová verze. Není nutné vytvářet novou tabulku nebo token. Nová instalace: spusť `setup` a podle návodu vytvoř webovou aplikaci. Pravidla (denní fond, zaokrouhlení atd.) zůstávají místní, nastav je stejně na všech zařízeních. Synchronizují se denní záznamy, revize a mazání, ne PIN, historie a osobní nastavení. Na všech zařízeních zapni automatickou synchronizaci v Nastavení, má-li se provádět po změně, startu, návratu online a každých 5 minut.

## Změny 2.1

- Světlé a tmavé neutrální povrchy, jemný, klasický, kontrastní a tmavý pracovní profil; modrá #003DA5 a oranžová #FF5F00 jako akcent.
- V nastavení se zadávají hodiny (např. 8,5) a dny dovolené (např. 25,5). Přijímá se desetinná čárka i tečka; interní čas zůstává v minutách.
- Párování GAS: v Apps Scriptu spusť funkci setup a z protokolu zkopíruj kód. Zadej adresu /exec a kód, klikni Ověřit a spárovat. Po úspěchu se kód uloží a pole zůstane prázdné (bezpečnostní maskování). Starý GAS lze ověřit bez zapisování dat.
- Windows: pravý klik na ikonu vedle hodin → Widget na ploše, nebo tlačítko Widget Windows v editoru. Miniokno lze přetáhnout a připnout nad ostatní okna. Živý indikátor v tray ukazuje zbývající čistý fond: 1:59 → 1h, 1:00 → 1h, 0:59 → 59m, 0:00 → 0m. Mimo práci se zobrazuje neutrální ikona.
- Rychlé akce a přehled chybějících záznamů, výrazný předpokládaný odchod, vstupní průvodce nastavením.

## Výpočty a funkce

- Příchod/odchod libovolně mnohokrát denně, zkrácený formát 755, automatické ukládání platných vstupů a vrácení posledního tlačítkového zápisu. Korekce jen pro tlačítka, ne ruční zadání.
- Při běhu přes půlnoc se směna rozdělí. Ruční odchod před příchodem potvrď při opuštění pole. Pokud aplikace nebyla spuštěná o půlnoci, starší otevřený interval potvrď jako noční směnu nebo jej oprav, aby nevznikly fiktivní hodiny. Přestávka je počítána po jednotlivých kalendářních dnech; u noční směny přes půlnoc zkontroluj ruční započtení přestávky.
- Fond po dnech týdne, zaokrouhlování čisté práce na nejbližších 5/10/15 min (vypnuto ve výchozím stavu), volitelné saldo od počátku evidence, prognóza potřebného průměru na zbývající pracovní dny. Nové pravidlo zpětně přepočítá historické dny. Český kalendář svátků.
- Dovolená, nemoc, náhradní volno, lékař, cesta, školení a home office mohou doplnit chybějící denní fond kreditem; při částečné absenci zadej kredit ručně. Nejde o výpočet mzdy ani právně závaznou evidenci. Dovolená se interně počítá v minutách, v nastavení a statistikách je přepočtena na dny podle výchozího denního fondu. Čerpání se počítá z evidovaných kreditů, včetně zadané budoucí dovolené.
- Barevný kalendář, roční přehled, historie posledních 1000 lokálních změn (zobrazuje 100 nejnovějších), CSV/XLSX, tisk/PDF přes dialog operačního systému, denní zálohy a JSON export.
- PIN: PBKDF2 hash se solí, omezení opakování chybných pokusů. Jde pouze o místní zámek rozhraní, nikoli šifrování dat či kryptografickou ochranu proti přístupu uživatele OS. Biometrie nebyla implementována; PIN splňuje zvolenou alternativu. Zálohy plného stavu mohou obsahovat soukromé údaje a GAS klíč. Přenosné exporty JSON PIN a klíč neobsahují.
- Kontrola dostupnosti stabilního GitHub vydání ručně a jednou denně při startu. Release workflow vytváří předběžná vydání; po otestování změň v GitHub Releases stav na stabilní, aby je klient našel přes endpoint `releases/latest`.

## GitHub – Martin-CHT/dochazka

Repozitář byl založen na účtu Martin-CHT. Obsahuje pouze zdrojové soubory a automatizaci, nikoliv soukromé záznamy. Generované ikony, HTML a binární soubory vznikají během sestavení.

### Sestavení a nasazení

- Actions → Sestavení Docházky → Run workflow. Výstupy jsou v Artifacts u dokončeného běhu: Windows ZIP, HTML, GAS a Android APK. APK bez vlastního klíče je `Dochazka-test.apk`, podepsané dočasným debug klíčem. Nový běh může mít jiný klíč, takže bez odinstalace nemusí být možné aktualizovat.
- Pro stabilní APK použij v Android Studio Build → Generate Signed Bundle / APK → APK → Create new keystore (uchovej jej bezpečně mimo GitHub). Do repo Settings → Secrets and variables → Actions vlož `ANDROID_KEYSTORE_BASE64` (base64 celého binárního keystore), `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS` a `ANDROID_KEY_PASSWORD`. Pro vytvoření base64 na Windows můžeš použít grafický nástroj nebo např. `certutil -encode dochazka.jks dochazka-base64.txt`, poté zkopíruj pouze base64 obsah bez hlavičky/konce. Tajné údaje nedávej do kódu ani chatu. S těmito secrets vznikne `Dochazka.apk` podepsané vlastním stabilním klíčem.
- Settings → Pages → Source: GitHub Actions. Spusť workflow GitHub Pages – Docházka PWA. Po úspěchu bude odkaz uveden v jobu deploy; očekávaná adresa `https://martin-cht.github.io/dochazka/`. Otevři web a v Edge/Chrome použij Instalovat aplikaci.
- Po praktickém otestování vytvoř tag `v2.1.0`, workflow připraví předběžný Release. Neoznačuj jej za stabilní před testem Windows a Android.

## Testování a omezení tohoto sestavení

Původní testy, nové jednotkové testy a simulované GAS rozhraní prošly; Windows amd64 binárka byla skutečně sestavena. V dostupném prostředí není Windows, Android SDK ani přístup ke stažení SDK. APK nebylo sestaveno, Android zdroje a CI nebyly prakticky zkompilovány; grafické testování Chromium blokuje administrátorská politika. Reálné GAS nasazení nebylo testováno. Před nasazením zálohuj data a otestuj nový soubor na kopii. Nativní popup používá vlastní Go výpočty a je třeba ověřit jejich shodu s JS za reálného běhu. Android widget je kandidát k testování, nikoli ověřená produkční funkce. Tiskový výkaz PDF je tisk do souboru, ne vlastní PDF engine. Instalátor Windows nebyl sestaven; dostupná je přenosná verze.
