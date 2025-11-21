# Ollama Email Task Extraction

## 1. Použití modelu Ollama

Kód pokrývá volání modelu Ollama a pomocí něj vyhodnocuje jednotlivé e-mailové endpointy. Model extrahuje nejdůležitější úkoly, určujě odpovědnou osobu a odhadovaný termín dokončení (weekday + time).

## 2. Prompt a volání modelu

Původně byly testovány i více volání na model (multiple calls), ale výsledky byly horší a méně konzistentní. Nejlepších výsledků bylo dosaženo **českým promptem** – anglický prompt měl o něco slabší shodu s požadovaným výstupem.

## 3. Priority

Priority v některých případech nesedí přesně podle předlohy – jedná se o cílený rozpor pro testování. Pro vyhodnocení priority byla vytvořena **deterministická funkce**, která správně dopočítá, že třetí email má nejkratší čas na splnění a tím pádem nejvyšší prioritu. Prioritní kritéria lze upravit podle potřeby.

## 4. Formát dat

Jelikož žádný task by neměl mít due datetime pouze s datem, pro tasky bez explicitně požadovaného termínu jsem zvolil pravé poledne.

## 5. Stabilita a doporučení pro produkci

Model jeví mírnou nekonzistenci mezo voláními. Pro produkční využití bych doporučil volání modelu obohatit **RAGem (Retrieval-Augmented Generation)** s předzpracovanými a správně strukturovanými e-maily. To by mělo významně zvýšit přesnost a konzistenci výsledků.


