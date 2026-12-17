from pathlib import Path
import base64
p=Path(__file__).parent
h=(p/'index.html').read_text();css=(p/'style.css').read_text();js=(p/'app.js').read_text();gas=(p/'Code.gs').read_text();logo='data:image/png;base64,'+base64.b64encode((p/'logo.png').read_bytes()).decode()
h=h.replace('src="logo.png"','src="'+logo+'"').replace('href="icon-192.png"','href="'+logo+'"').replace('<link rel="manifest" href="manifest.webmanifest">','')
h=h.replace('<link rel="stylesheet" href="style.css"><script defer src="app.js"></script>', '<meta name="dochazka-standalone" content="1"><meta http-equiv="Content-Security-Policy" content="default-src \'none\'; script-src \'unsafe-inline\'; style-src \'unsafe-inline\'; img-src data: blob:; connect-src https://script.google.com https://script.googleusercontent.com https://api.github.com; base-uri \'none\'; form-action \'none\'"><style>'+css+'</style>')
h=h.replace('Data jsou v souboru <code>dochazka-data.json</code> vedle EXE. Před každým uložením vzniká předchozí verze <code>.bak</code>.','Data jsou v místním úložišti aplikace nebo prohlížeče. Exportuj zálohu JSON před smazáním dat či odinstalací.').replace('Ukonči aplikaci tlačítkem Ukončit vpravo nahoře. Pouhé zavření okna nemusí ukončit místní server.','Platné změny se ukládají automaticky.').replace('Tabulku nesdílej veřejně;','Přímé připojení z HTML může blokovat CORS. Tabulku nesdílej veřejně;').replace('</body>', '<script type="text/plain" id="gasEmbedded">'+gas+'</script><script>'+js+'</script></body>')
(p/'Dochazka.html').write_text(h)
