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

Projekt `android/` vyžaduje JDK 17, Android SDK 35 a Gradle 8.9. Verze min. Android 8 (API 26). V Android Studio otevři složku `android`, nebo použij GitHub Actions podle návodu níže. Součástí projektu jsou widgety 2×2, 4×2 a 4×4. Přidání: dlouze podrž plochu telefonu → Widgety → Docházka → vybrat velikost. Tlačítka widgetu otevírají aplikaci a předávají akci; PIN je respektován. Widget se po změně v aplikaci aktualizuje okamžitě a mimo otevřenou aplikaci používá poslední místní stav a přepočítává jej při systémovém obnovení, obvykle nejdříve po 30 minutách. Nový den nebo změna na jiném zařízení vyžaduje otevření aplikace / synchronizaci. Oznámení a detekce Wi-Fi fungují při běhu aplikace, ne jako nepřetržitý Android foreground service. Android může vyžadovat povolení oznámení, přesné polohy a zapnuté služby polohy kvůli SSID. Prohlížeče název sítě neposkytují.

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
