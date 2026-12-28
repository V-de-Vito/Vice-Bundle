'use strict';
// L'interface du launcher. Tout ce qui touche au PC passe par le moteur (/api/...).
let T = {}, E = null, ecran = 'accueil', S = { appli: 0, q: 0, sujet: 1, quoi: '', avant: '', controles: null, trad: '', bilan: null, sur: '', apercu: '', envoi: null, occupe: false };
const LG = { fr: 'Français', en: 'English', es: 'Español', pt: 'Português', ru: 'Русский', zh: '简体中文', tr: 'Türkçe' };
const t = (k, ...a) => { const x = T[k] && (T[k][E ? E.reglages.langue : 'fr'] || T[k].en) || k; return x.replace(/\{(\d)\}/g, (_, n) => a[n - 1] ?? ''); };
const api = async (q, d) => { const r = await fetch('api/' + q, { method: 'POST', headers: { 'X-Launcher': '1' }, body: JSON.stringify(d || {}) }); return r.json(); };
const h = (n, p, ...c) => {
  const e = document.createElement(n);
  for (const k in p || {}) { if (p[k] == null || p[k] === false) continue; if (k === 'clic') e.addEventListener('click', p[k]); else if (k === 'c') e.className = p[k]; else if (k === 'style') e.style.cssText = p[k]; else e.setAttribute(k, p[k] === true ? '' : p[k]); }
  for (const x of c.flat(9)) if (x != null && x !== false) e.append(x);
  return e;
};
const ic = (d, n = 20, w = 2, coul = 'currentColor') => { const s = document.createElementNS('http://www.w3.org/2000/svg', 'svg'); for (const [k, v] of Object.entries({ width: n, height: n, viewBox: '0 0 24 24', fill: 'none', stroke: coul, 'stroke-width': w, 'stroke-linecap': 'round', 'stroke-linejoin': 'round', 'aria-hidden': 'true' })) s.setAttribute(k, v); const p = document.createElementNS('http://www.w3.org/2000/svg', 'path'); p.setAttribute('d', d); s.append(p); return s; };
const OK = 'M20 6L9 17l-5-5', NON = 'M12 5v9M12 19v.01';
let minuteur;
// En grand ou en plein écran, tout grandit ensemble au lieu de s'écarter.
const taille = () => { const z = Math.max(1, Math.min(3, innerWidth / 1184, innerHeight / 761)), b = document.body.style; b.zoom = z; b.width = innerWidth / z + 'px'; b.height = innerHeight / z + 'px'; };
addEventListener('resize', taille); taille();
const vue = (n) => `img/${E && E.reglages.langue !== 'fr' && !/^j_/.test(n) ? 'en/' : ''}${n}.jpg`; // les écrans des applis : français, ou anglais pour les autres langues
const mot = (k) => { const m = document.getElementById('mot'); m.textContent = T[k] ? t(k) : k; m.classList.add('la'); clearTimeout(minuteur); minuteur = setTimeout(() => m.classList.remove('la'), 5000); };
const jeu = () => (E.jeux || []).find((j) => j.dossier === E.reglages.jeu);
const aller = (e) => { ecran = e; S.sur = ''; document.getElementById('page').scrollTop = 0; dessiner(); if (e === 'depannage') controler(); if (e === 'envoye' || e === 'bug') suivre(); };
const faire = async (q, d) => { const r = await api(q, d); if (r && r.erreur != null && !r.reglages) { if (r.erreur) mot(r.erreur); return null; } if (r && r.reglages) { E = r; dessiner(); } return r; };
const NEUF = (a, b) => { const x = (a || '0').split('.').map(Number), y = (b || '0').split('.').map(Number); for (let i = 0; i < 3; i++) if ((x[i] || 0) !== (y[i] || 0)) return (x[i] || 0) > (y[i] || 0); return false; };

const APPLIS = [['empire', 'Vice Empire', '#ff8a99', '#4b1526', 'j_labo'], ['imo', 'Vice Imo', '#7fe0b4', '#0e3d31'], ['auto', 'Vice Auto', '#ffb46b', '#4a2408'], ['garage', 'Vice Garage', '#8fc6ff', '#10304f'], ['casino', 'Casino', '#d0b0ff', '#33175c', 'j_combat'], ['jobs', 'Vice Jobs', '#ffd866', '#4a3706', 'j_taxi'], ['bourse', 'apBourse', '#6fe3a0', '#0c3a24'], ['crypto', 'Vice Crypto', '#ffda00', '#3b2f00']];
// Le journal des versions : [titre, clés]. Une nouvelle version s'ajoute en haut.
const VERSIONS = [
  { v: '2.2.0', nouveau: ['da1', 'da2', 'da3', 'da4', 'da5', 'da6', 'da7', 'da8'], corrige: ['db1', 'db2', 'db3'], connu: ['dc1', 'dc2', 'x1', 'x2', 'x3', 'x4', 'x5'] },
  { v: '2.0.1', nouveau: ['m1', 'm2', 'm3', 'm4', 'm5', 'm6', 'm7'], corrige: ['c1', 'c2', 'c3', 'c4', 'c5', 'c6', 'c7', 'c8', 'c9', 'c10', 'c11'], connu: ['x1', 'x2', 'x3', 'x4', 'x5'] },
  { v: '2.0.0', nouveau: ['v1', 'v2', 'v3', 'v4', 'v5'] }];
const CREDITS = [
  ['gTrad', [['Русский', 'yukisleep', '', 'k26'], ['简体中文', 'GANK2022', '', 'k27'], ['Türkçe', 'Saempty', '', 'k28']]],
  ['gMoteur', [['VISE', 'letilav0', 'MIT', 'k1'], ['Kerosene', 'ACDevkit', 'MIT', 'k2'], ['ViceHook', 'Ethan Aldrich', 'MIT', 'k3'], ['Luau', 'Roblox, Lua.org', 'MIT', 'k4']]],
  ['gApplis', [['Vice Drugs', 'Sylvester, Vito98', 'CC BY-NC 4.0', 'k5'], ['Vice Imo', 'Yasuyoshi, Vito98', 'MIT', 'k6'], ['Vice Crypto', 'Yasuyoshi', '', 'k31'], ['Vice Living', 'pictoe', '', 'k7'], ['AUTOVice', 'GusM', '', 'k8'], ["Vente d'armes 2.35", 'THUOT', 'CC BY-NC 4.0', 'k9'], ['Bank Heist Mod 1.0.4', 'SIEMIPIER', 'MIT', 'k10'], ['phone-kit', 'dazacode', 'MIT, Apache 2.0', 'k11'], ['vise-trailer', 'bagelshootingvertigo', '', 'k11'], ['Palmshift', 'Piixell', '', 'k11'], ['Pump & Dump', '', '', 'k12']]],
  ['gJeux', [['VC Network', 'ADR821', 'GPL 3.0', 'k13'], ['PandaMart', 'Leering', 'MIT', 'k13'], ['Tee Time 0.7.5', 'Vadim Pavliukevich', '', 'k14'], ['Fight Club VI', 'eyedeuh', '', 'k15']]],
  ['gDonnees', [['GTA VI Landmarks Data', 'gtadb.org', 'CC BY 4.0', 'k16'], ['Open All Interiors', 'AvixWinner', '', 'k17'], ['rage.tools', 'rage.tools', '', 'k17'], ['GTA VI Data Dumps', 'DurtyFree', '', 'k18'], ['Open GTA 6 Map', 'fbritoferreira', 'CC BY 4.0', 'k19']]],
  ['gVisuel', [['Lucide', 'Lucide', 'ISC', 'k20'], ['Phosphor', 'Phosphor', 'MIT', 'k21'], ['Barlow', 'Jeremy Tribby', 'OFL 1.1', 'k22'], ['Manrope', 'The Manrope Project Authors', 'OFL 1.1', 'k22'], ['Inter', 'Rasmus Andersson', 'OFL 1.1', 'k22'], ['Fira Sans', 'Carrois Corporate, Mozilla', 'OFL 1.1', 'k29'], ['Noto Sans SC', 'Adobe, Google', 'OFL 1.1', 'k30'], ['Eadweard Muybridge', '', '@domaine', 'k23'], ['MakeHuman, MPFB', 'Carnegie Mellon University', 'CC0', 'k24'], ['go-webview2', 'jchv', 'MIT', 'k25']]]];
const NAV = [['accueil', 'M3 11l9-8 9 8v10h-6v-6H9v6H3z'], ['installer', 'M12 3v12M7 10l5 5 5-5M4 21h16'], ['nouveautes', 'M12 2l2.600 6.800L21.500 9l-5.500 4.400L18 20.500l-6-4-6 4 2-7.100L2.500 9l6.900-.2z'], ['decouvrir', 'M4 4h7v7H4zM13 4h7v7h-7zM4 13h7v7H4zM13 13h7v7h-7z'], ['traduire', 'M4 5h9M8.5 3v2M11 5c-1 4-3.5 6.5-7 8M6 8c1 2 3 4 5 5M12 21l4.5-10L21 21M13.500 18h6'], ['depannage', 'M14 7a4 4 0 0 1 5-4l-3 3 2 2 3-3a4 4 0 0 1-5 5l-9 9-3-3z'], ['bug', 'M4 4h16v12H9l-5 5zM12 7v4M12 13v.01'], ['credits', 'M12 21C5 15 3 12 3 8.5A4.500 4.500 0 0 1 12 7a4.500 4.500 0 0 1 9 1.500C21 12 19 15 12 21z'], ['reglages', 'M4 7h10M18 7h2M4 17h2M10 17h10M16 5v4M8 15v4']];
const PERE = { progression: 'installer', termine: 'installer', envoye: 'bug' };

// L'appel aux retours : en grand (page Mises à jour) ou en une bande (accueil, fin d'installation).
const BULLE = 'M4 4h16v12H9l-5 5zM12 7v4M12 13v.01';
const versBug = () => aller('bug');
const appel = () => h('div', { c: 'appel' }, h('div', { c: 'col', style: 'gap:12px' }, h('h2', {}, t('retTitre')), h('p', {}, t('retTexte')), h('p', { c: 'fort' }, t('retFort')), h('button', { c: 'b gros sombre', clic: versBug }, ic(BULLE, 22, 2.4), t('bug'))),
  h('div', { c: 'aide' }, h('h3', {}, t('retAide')), [1, 2, 3, 4].map((i) => h('div', { c: 'ligne', style: 'align-items:flex-start' }, h('span', { c: 'n' }, i), t('ret' + i))), h('p', { style: 'font-size:15px' }, t('retJoint'))));
const bande = (court) => h('div', { c: 'bande' }, ic(BULLE, 30, 2.2), h('div', { style: 'flex:1;min-width:0' }, h('b', {}, t('retTitre')), h('span', {}, court ? t('retCourt') : t('retFort') + ' ' + t('retCourt'))), h('button', { c: 'b sombre', clic: versBug }, t('bug')));

// Le don : volontaire, il ne débloque rien.
const don = () => h('section', { c: 'don' }, ic('M12 21C5 15 3 12 3 8.500A4.500 4.500 0 0 1 12 7a4.500 4.500 0 0 1 9 1.500C21 12 19 15 12 21z', 34, 2.2, '#ff8a99'), h('div', { style: 'flex:1;min-width:0' }, h('h2', {}, t('donTitre')), h('p', { c: 'doux' }, t('donTexte')), h('p', { c: 'pale' }, t('donMerci'))), h('button', { c: 'b or', style: 'white-space:nowrap', clic: () => faire('ouvrir', { cle: 'don' }) }, t('donBouton')));

const P = {};
P.nouveautes = () => {
  const liste = (titre, l, d, coul) => l && h('div', { c: 'col', style: 'gap:9px' }, h('h3', { style: 'color:' + coul }, t(titre)), l.map((k) => h('div', { c: 'point' }, h('span', { style: 'color:' + coul }, ic(d, 18, 2.8)), h('span', {}, t(k)))));
  return h('div', { c: 'page' }, h('div', {}, h('h1', {}, t('nouveautes')), h('p', { c: 'doux', style: 'margin-top:6px;font-size:17px' }, t('majIntro')), h('p', { c: 'rappel', style: 'margin-top:12px' }, ic('M6 8a6 6 0 0 1 12 0c0 7 3 8 3 8H3s3-1 3-8M10 20h4', 20, 2.2, '#ffd070'), h('span', {}, t('rappel')))), appel(),
    VERSIONS.map((x) => h('section', { c: 'boite ver' }, h('div', { c: 'ligne' }, h('h2', {}, t('majAvant', x.v)), E.bundle === x.v && h('span', { c: 'etq', style: 'background:var(--or)' }, t('dejaInstalleIci'))),
      x.corrige ? h('div', { c: 'deux2' }, h('div', { c: 'col', style: 'gap:20px' }, liste('majNouveau', x.nouveau, 'M12 5v14M5 12h14', 'var(--or)'), liste('majConnu', x.connu, NON, 'var(--orange)')), liste('majCorrige', x.corrige, OK, 'var(--vert)')) : liste('majNouveau', x.nouveau, 'M12 5v14M5 12h14', 'var(--or)'))), don());
};
P.accueil = () => {
  const j = jeu(), neuf = j && j.installe && j.version && (NEUF(E.enligne, j.version) || NEUF(E.bundle, j.version));
  const v = NEUF(E.enligne, E.bundle) ? E.enligne : E.bundle;
  const etat = !j ? [NON, 'eAucun', '', '#ffd070'] : j.pause ? [NON, 'ePause', '', '#ffd070'] : !j.installe ? [NON, 'ePas', '', '#ffd070'] : neuf ? [NON, 'eNeuf', v, '#ffd070'] : [OK, 'eAJour', j.nom, '#9fe8b8'];
  const ville = document.createElementNS('http://www.w3.org/2000/svg', 'svg'); ville.setAttribute('viewBox', '0 0 964 452'); ville.setAttribute('preserveAspectRatio', 'xMidYMid slice'); ville.setAttribute('aria-hidden', 'true');
  ville.innerHTML = '<circle cx="640" cy="258" r="128" fill="#ffd070"/><path d="M0 330V268h34v-30h30v22h26v-52h36v60h22v-34h40v44h28v-70h26v70h34v-26h38v38h30v-58h34v46h40v-24h30v36h44v-66h30v78h40v-44h34v30h30v-62h40v66h36v-30h30v44h38v-72h32v60h34v-28h36v38h44v28z" fill="#5b2278"/><rect y="326" width="964" height="126" fill="#4b1c68"/><path d="M560 346h170M584 366h124M604 388h86M622 410h52" stroke="#ffd070" stroke-width="5" stroke-linecap="round" opacity=".75"/>';
  return h('div', {}, E.redemarrer && h('div', { style: 'background:var(--or);color:var(--encre);padding:10px 44px;font-weight:600' }, t('relance')),
    h('div', { c: 'haut' }, ville,
      h('img', { c: 'tel', src: vue('imo1'), alt: '', style: 'right:252px;top:112px;width:216px;transform:rotate(-5deg)' }), h('img', { c: 'tel', src: vue('empire1'), alt: '', style: 'right:56px;top:84px;width:228px;transform:rotate(4deg)' }),
      h('div', { c: 'titre' }, h('h1', {}, 'Bundle Vice'), h('p', { c: 'phrase' }, t('phrase')), h('div', { c: 'ligne', style: 'font-weight:600' }, ic(etat[0], 22, 2.6, etat[3]), h('span', {}, t(etat[1], etat[2]))),
        h('div', { c: 'ligne', style: 'padding-top:6px;flex-wrap:wrap' },
          j && j.installe && !neuf ? h('button', { c: 'b or gros', clic: jouer }, t('jouer')) : h('button', { c: 'b or gros', clic: neuf ? installer : () => aller('installer') }, t(neuf ? 'mettreAJour' : 'installer')),
          j && j.installe && (neuf ? h('button', { c: 'b', style: 'background:var(--cote);min-height:54px', clic: jouer }, t('jouer')) : h('button', { c: 'b', style: 'background:var(--cote);min-height:54px', clic: () => aller('installer') }, t('installerReparer')))), h('p', { c: 'rappel' }, ic('M6 8a6 6 0 0 1 12 0c0 7 3 8 3 8H3s3-1 3-8M10 20h4', 20, 2.2, '#ffd070'), h('span', {}, t('rappel')))),
      h('div', { c: 'langues', role: 'group', 'aria-label': t('langueLauncher') }, ic('M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18zM3 12h18M12 3c3 3 3.600 6 3.600 9S15 18 12 21c-3-3-3.600-6-3.600-9S9 6 12 3z', 20, 2, '#ffd070'),
        Object.keys(LG).map((g) => h('button', { c: g === E.reglages.langue ? 'on' : '', 'aria-pressed': String(g === E.reglages.langue), clic: () => faire('langue', { langue: g }) }, LG[g])), h('button', { c: 'plus', title: t('ajouterLangue'), 'aria-label': t('ajouterLangue'), clic: () => aller('traduire') }, ic('M12 5v14M5 12h14', 18, 3)))),
    bande(), h('div', { c: 'accueil2' }, h('div', { c: 'col', style: 'gap:6px' }, h('h2', { style: 'margin-bottom:4px' }, t('nouveau')), ['n1', 'n2', 'n3', 'n4'].map((k) => h('span', { c: 'doux' }, t(k))), h('button', { c: 'lien', clic: () => aller('nouveautes') }, t('voirMaj'))),
      h('div', { c: 'col' }, h('h2', {}, t('septApplis')), h('div', { c: 'applis' }, APPLIS.map((a, i) => h('button', { clic: () => { S.appli = i; aller('decouvrir'); } }, h('img', { src: `img/ic_${a[0]}.png`, alt: '' }), t(a[1])))))));
};
P.installer = () => {
  const j = jeu(), r = E.reglages, cases = [['Bundle Vice', 'pBundle', true], ['VISE', 'pVise', true], ['Kerosene', 'pKero', r.kerosene, 'kerosene'], [t('pPhotosNom'), 'pPhotos', r.photos, 'photos']];
  return h('div', { c: 'page' }, h('div', {}, h('h1', {}, t('installer')), h('p', { c: 'doux', style: 'margin-top:6px;font-size:17px' }, t('instIntro'))),
    h('div', { c: 'bande', id: 'avant' }, ic('M12 3L2 20h20zM12 10v4M12 17v.01', 32, 2.2), h('div', { style: 'flex:1;min-width:0' }, h('b', {}, t('avTitre')), h('span', {}, t('avTexte'))), h('button', { c: 'b sombre', clic: versBug }, t('bug'))),
    h('div', { c: 'deux', style: 'grid-template-columns:repeat(2,minmax(0,1fr))' },
      h('div', { c: 'col', style: 'gap:10px' }, h('h3', {}, t('ou')), !(E.jeux || []).length && h('p', { c: 'doux' }, t('aucunJeu')),
        (E.jeux || []).map((x) => h('button', { c: 'jeu' + (x === j ? ' on' : ''), 'aria-pressed': String(x === j), title: x.dossier, clic: () => faire('jeu', { jeu: x.dossier }) }, h('span', { c: 'rond' }), h('span', { c: 'c' }, h('span', { style: 'font-size:17px;font-weight:700' }, x.nom), h('span', { c: 'pale coupe', style: 'font-weight:400' }, x.court)), h('span', { style: 'font-size:14px;color:var(--vert)' }, x.pause ? t('enPause') : x.installe ? t('dejaInstalle') + (x.version ? ' ' + x.version : '') : t('trouve')))),
        h('div', { c: 'ligne', style: 'gap:28px;flex-wrap:wrap' }, h('button', { c: 'lien', clic: () => faire('dossier') }, t('autreDossier')), h('button', { c: 'lien', clic: () => faire('chercher') }, t('chercherEncore')))),
      h('div', { c: 'col', style: 'gap:8px' }, h('h3', {}, t('quoi')), cases.map((c) => h(c[3] ? 'button' : 'div', { c: 'case', role: c[3] ? 'checkbox' : null, 'aria-checked': c[3] ? String(!!c[2]) : null, clic: c[3] ? () => faire('option', { cle: c[3], oui: !c[2] }) : null }, h('span', { c: 'k' + (c[2] ? ' on' : '') }, c[2] && ic(OK, 16, 3.4, '#241003')), h('span', {}, h('b', {}, c[0]), h('span', { c: 'pale' }, t(c[1]))))),
        h('h3', { style: 'margin-top:8px' }, t('langueMod')), h('div', { c: 'quatre' }, Object.keys(LG).map((g) => h('button', { c: g === r.langueMod ? 'on' : '', 'aria-pressed': String(g === r.langueMod), clic: () => faire('langue', { mod: g }) }, LG[g]))))),
    h('div', { c: 'ligne entre', style: 'gap:24px;position:sticky;bottom:0;z-index:2;background:var(--fond);padding:12px 0;margin-bottom:-12px' }, h('span', { c: 'doux', style: 'font-size:15px' }, j ? t('instSur', j.nom) : ''), h('button', { c: 'b or gros', disabled: !j, clic: installer }, t(j && j.installe ? (j.version && NEUF(NEUF(E.enligne, E.bundle) ? E.enligne : E.bundle, j.version) ? 'mettreAJour' : 'reinstaller') : 'installer'))));
};
P.progression = () => {
  const x = E.tache || { pct: 0, etape: 0, journal: [] }, rate = x.finie && x.code !== 0, as = [['as1', 'empire1'], ['as2', 'garage1'], ['as3', 'jobs1']][Math.min(2, Math.floor(x.pct / 34))];
  if (rate) return h('div', { c: 'page' }, h('div', {}, h('h1', {}, t('rate')), h('p', { c: 'doux', style: 'margin-top:8px;font-size:17px;max-width:720px' }, x.code === 3 ? t('jeuOuvert') : t('rateAide'))), h('div', { c: 'journal', style: 'flex:1' }, x.journal.slice(-14).map((l) => h('div', {}, l))), h('div', { c: 'ligne' }, h('button', { c: 'b or gros', clic: () => lancer(x.quoi) }, t('reessayer')), h('button', { c: 'b', style: 'min-height:56px', clic: () => { S.sujet = 0; aller('bug'); } }, t('bug'))));
  return h('div', { c: 'page' }, h('div', { c: 'ligne entre', style: 'align-items:flex-end' }, h('div', {}, h('h1', {}, t(x.quoi === 'retirer' ? 'retraitEnCours' : 'encours')), h('p', { c: 'doux', style: 'margin-top:6px;font-size:17px' }, t('et' + Math.min(4, x.etape)) + '...')), h('span', { c: 'pct' }, x.pct + ' %')),
    h('div', { c: 'barre', role: 'progressbar', 'aria-valuenow': x.pct }, h('div', { style: `width:${x.pct}%` })),
    h('div', { c: 'deux' }, h('div', { c: 'col', style: 'gap:4px' }, [0, 1, 2, 3, 4].map((i) => h('div', { c: 'etape' + (i < x.etape || x.finie ? ' ok' : i === x.etape ? ' la' : '') }, h('span', { c: 'o' }, (i < x.etape || x.finie) && ic(OK, 14, 4, '#0d2415')), t('et' + i))), h('div', { c: 'journal', style: 'margin-top:14px;min-height:140px' }, x.journal.slice(-5).map((l) => h('div', { c: 'coupe' }, l)))),
      h('div', { c: 'astuce' }, h('div', {}, h('h2', { style: 'margin-bottom:8px' }, t(as[0])), h('p', { style: 'color:#f0e4f7' }, t(as[0] + 't'))), h('img', { src: vue(as[1]), alt: '' }))));
};
P.termine = () => {
  const j = jeu() || {}, parti = E.tache && E.tache.quoi === 'retirer';
  const tete = (a, b) => h('div', { c: 'ligne', style: 'gap:18px' }, h('span', { c: 'rondok' }, ic(OK, 34, 3, '#0d2415')), h('div', {}, h('h1', {}, a), h('p', { c: 'doux', style: 'margin-top:4px;font-size:17px' }, b)));
  if (parti) return h('div', { c: 'page' }, tete(t('retire'), t('retireTexte')), h('div', { c: 'ligne' }, h('button', { c: 'b or', clic: () => aller('accueil') }, t('retourAccueil'))));
  return h('div', { c: 'page' }, h('div', { c: 'deux', style: 'grid-template-columns:minmax(0,1fr) minmax(0,1fr)' }, h('div', { c: 'col', style: 'gap:20px' }, tete(t('pret'), t('pretTexte', j.version || E.bundle, j.nom)), h('h2', {}, t('premieres')), [1, 2, 3, 4].map((i) => h('div', { c: 'pas' }, h('span', { c: 'num' }, i), h('div', {}, h('h3', {}, t('d' + i)), h('p', { c: 'doux' }, t('d' + i + 't'))))), bande(true), h('div', { c: 'ligne bas' }, h('button', { c: 'b or gros', clic: jouer }, t('jouer')), h('button', { c: 'b', style: 'min-height:56px', clic: () => aller('decouvrir') }, t('decouvrirMod')))), h('div', { c: 'photo-c' }, h('img', { c: 'photo', src: 'img/j_tel2.jpg', alt: '' }))));
};
P.decouvrir = () => {
  const a = APPLIS[S.appli], f = t('a_' + a[0]).split('|');
  return h('div', { c: 'dec' }, h('aside', {}, APPLIS.map((x, i) => h('button', { c: i === S.appli ? 'on' : '', clic: () => { S.appli = i; dessiner(); } }, h('img', { src: `img/ic_${x[0]}.png`, alt: '' }), t(x[1])))),
    h('div', { c: 'fiche', style: `background:${a[3]}` }, h('div', { c: 'col', style: 'gap:14px' }, h('h1', {}, t(a[1])), h('p', { style: 'font-size:17px;color:#f0eaf6' }, f[0]), h('h2', { style: 'margin-top:6px' }, t('commencer')), [1, 2, 3].map((i) => h('div', { c: 'ligne', style: 'align-items:flex-start' }, h('span', { c: 'n', style: `background:${a[2]}` }, i), f[i])), h('h2', { style: 'margin-top:6px' }, t('aussi')), [4, 5, 6].map((i) => h('span', { style: 'color:#f0eaf6' }, f[i]))),
      h('div', { c: 'ims' }, h('img', { src: vue(a[0] + '2'), alt: '', style: 'right:0;top:120px' }), h('img', { src: vue(a[0] + '1'), alt: '', style: 'left:0;top:0' }), a[4] && h('figure', {}, h('img', { src: `img/${a[4]}.jpg`, alt: f[7] }), h('figcaption', {}, f[7])))));
};
P.traduire = () => {
  const pas = (n, a, b, ...c) => h('div', { c: 'pas' }, h('span', { c: 'num' }, n), h('div', {}, h('h3', {}, t(a)), b && h('p', { c: 'doux' }, t(b)), c));
  const nom = h('input', { id: 'langue', value: S.trad, maxlength: 40, placeholder: 'Italiano', 'aria-label': t('t1') }); nom.addEventListener('input', () => { S.trad = nom.value; });
  const b = S.bilan;
  return h('div', { c: 'page' }, h('div', {}, h('h1', {}, t('tradTitre')), h('p', { c: 'doux', style: 'margin-top:6px;font-size:17px' }, t('tradIntro'))),
    h('div', { c: 'deux' }, h('div', { c: 'col', style: 'gap:18px' },
      pas(1, 't1', null, h('div', { c: 'ligne', style: 'margin-top:8px' }, nom, h('button', { c: 'b or', style: 'white-space:nowrap', clic: async () => { const r = await api('traduire', { nom: S.trad }); if (r.erreur) mot(r.erreur); } }, t('t1b')))), pas(2, 't2', 't2t'),
      pas(3, 't3', 't3t', h('div', { c: 'ligne', style: 'margin-top:8px' }, h('button', { c: 'b', clic: async () => { const r = await api('controler', { nom: S.trad }); if (r.erreur) mot(r.erreur); else { S.bilan = r; dessiner(); } } }, t('t3b')), h('button', { c: 'b', clic: () => faire('ouvrir', { cle: 'traduction' }) }, t('t3ouvrir'))), b && h('p', { style: `margin-top:10px;font-weight:600;color:${b.fautes.length ? 'var(--orange)' : 'var(--vert)'}` }, b.fautes.length ? t('t3non', b.faits, b.total, b.fautes.length) : t('t3ok', b.faits, b.total)), b && b.fautes.length > 0 && h('div', { c: 'journal', style: 'margin-top:8px;max-height:130px' }, b.fautes.slice(0, 30).map((x) => h('div', {}, x)))),
      pas(4, 't4', 't4t', h('button', { c: 'b', style: 'margin-top:8px', clic: async () => { const r = await api('envoyerTraduction', { nom: S.trad }); if (r.erreur) mot(r.erreur); } }, t('t4b')))),
      h('div', { c: 'col', style: 'gap:14px' }, h('h3', {}, t('ressemble')), h('div', { c: 'journal', style: 'font-size:15px' }, h('div', {}, '[a1b2c3d]'), h('div', {}, 'EN: Not enough money'), h('div', { style: 'color:var(--or)' }, 'TR: Non hai abbastanza soldi'), h('div', { style: 'margin-top:10px' }, '[9f4e0c2]'), h('div', {}, 'EN: Your car is ready at {1}'), h('div', { style: 'color:var(--or)' }, 'TR: La tua auto è pronta a {1}')), h('h3', {}, t('savoir')), [['%s  %d  {1}  $', 'r1'], ['Vice Empire, BuckMe, Weed…', 'r2'], [t('r3n'), 'r3'], [t('r4n'), 'r4']].map((x) => h('div', {}, h('div', { style: 'font-weight:700' }, x[0]), h('div', { c: 'doux', style: 'font-size:15px' }, t(x[1])))))));
};
P.depannage = () => {
  const c = S.controles, mal = c && c.some((x) => !x.bon && x.nom !== 'cErreurs');
  return h('div', { c: 'page' }, h('div', { c: 'deux' }, h('div', { c: 'col', style: 'gap:14px' }, h('div', {}, h('h1', {}, t('depannage')), h('p', { c: 'doux', style: 'margin-top:6px;font-size:17px' }, t('depIntro'))), !jeu() && h('p', {}, t('aucunJeu')),
    (c || []).map((x) => h('div', { c: 'ctl' + (x.bon ? '' : ' non') }, h('span', { c: 'o' }, ic(x.bon ? OK : NON, 16, 3.4, '#160d26')), h('span', {}, h('b', {}, t(x.nom)), h('span', { c: 'pale' }, t(x.detail, x.n))))),
    h('div', { c: 'ligne bas', style: 'flex-wrap:wrap' }, mal ? h('button', { c: 'b or', clic: installer }, t('reparer')) : h('button', { c: 'b or', disabled: !jeu(), clic: controler }, t('verifierEncore')), h('button', { c: 'b', clic: () => aller('bug') }, t('marchePas')))),
    h('div', { c: 'col', style: 'gap:8px' }, h('h2', { style: 'margin:6px 0 4px' }, t('faq')), [1, 2, 3, 4, 5].map((i) => h('div', { c: 'faq' }, h('button', { 'aria-expanded': String(S.q === i), clic: () => { S.q = S.q === i ? 0 : i; dessiner(); } }, h('span', {}, t('q' + i)), ic(S.q === i ? 'M5 12h14' : 'M12 5v14M5 12h14', 16, 3, '#ffd070')), S.q === i && h('p', {}, t('q' + i + 'r')))))));
};
const SUJETS = () => [t('sInstall'), 'Vice Empire', 'Vice Imo', 'Vice Auto', 'Vice Garage', 'Casino', 'Vice Jobs', t('apBourse'), 'Vice Crypto', t('sAutre')];
P.bug = () => {
  const j = jeu() || {}, quoi = h('textarea', { id: 'quoi', rows: 4, maxlength: 4000, placeholder: t('exQuoi') }), avant = h('input', { id: 'avant', maxlength: 500, placeholder: t('exAvant') }); quoi.value = S.quoi; avant.value = S.avant;
  quoi.addEventListener('input', () => { S.quoi = quoi.value; }); avant.addEventListener('input', () => { S.avant = avant.value; });
  return h('div', { c: 'page' }, h('div', {}, h('h1', {}, t('bug')), h('p', { c: 'doux', style: 'margin-top:6px;font-size:17px' }, t('bugIntro')), h('p', { style: 'margin-top:6px;font-weight:600;color:var(--or)' }, t('retFort') + ' ' + t('retCourt'))),
    h('div', { c: 'deux' }, h('div', { c: 'col', style: 'gap:10px' }, h('h3', {}, t('bugOu')), h('div', { c: 'puces' }, SUJETS().map((n, i) => h('button', { c: i === S.sujet ? 'on' : '', 'aria-pressed': String(i === S.sujet), clic: () => { S.sujet = i; dessiner(); } }, n))), h('label', { for: 'quoi', style: 'font-size:18px;font-weight:700;margin-top:6px' }, t('bugQuoi')), quoi, h('label', { for: 'avant', style: 'font-size:18px;font-weight:700' }, t('bugAvant')), avant),
      h('div', { c: 'boite' }, h('h3', {}, t('joint')), [['Bundle', j.version || E.bundle], ['Launcher', j.nom], ['VISE', j.vise], [t('jJournal'), t('jDerniere')], [t('jMods'), t('jNoms')]].map((x) => h('div', { c: 'ligne entre' }, h('span', { style: 'color:#cbbfdc' }, x[0]), h('b', { style: 'font-weight:600' }, x[1] || '-'))), h('p', { c: 'doux', style: 'font-size:15px' }, t('vieprivee')), h('button', { c: 'lien', clic: async () => { S.apercu = S.apercu ? '' : (await api('apercu', { bug: leBug() })).texte; dessiner(); } }, t(S.apercu ? 'cacher' : 'voir')), S.apercu && h('div', { c: 'journal', style: 'font-size:12px;white-space:pre-wrap;height:230px' }, S.apercu.slice(0, 200000)))),
    h('div', { c: 'ligne entre', style: 'gap:24px' }, h('span', { c: 'doux', style: 'font-size:15px' }, t(E.relais ? 'public' : 'publicPage')), h('button', { c: 'b or gros', style: 'white-space:nowrap', disabled: S.occupe || !jeu(), clic: envoyer }, t(S.occupe ? 'envoiEnCours' : 'envoyer'))),
    (E.reglages.rapports || []).length > 0 && h('button', { c: 'lien', clic: () => { S.envoi = null; aller('envoye'); } }, t('tesRapports')));
};
P.envoye = () => {
  const e = S.envoi, l = E.reglages.rapports || [], C = { recu: ['recu', '#8fc6ff'], page: ['page', '#d0b0ff'], corrige: ['corrige', '#9fe8b8'], ferme: ['ferme', '#cbbfdc'] };
  return h('div', { c: 'page', style: 'padding-top:50px' }, e && h('div', { c: 'ligne', style: 'gap:20px' }, h('span', { c: 'rondok', style: e.mode === 'page' ? 'background:var(--or)' : '' }, ic('M22 2L11 13M22 2l-7 20-4-9-9-4z', 32, 2.6, '#0d2415')), h('div', {}, h('h1', {}, t(e.mode === 'direct' ? 'merci' : 'presque')), h('p', { c: 'doux', style: 'margin-top:6px;font-size:18px;max-width:680px' }, e.mode === 'direct' ? t('merciN', e.numero) : t('presqueT')))),
    h('h2', {}, t('tesRapports')), h('div', { c: 'col', style: 'gap:10px' }, !l.length && h('p', { c: 'doux' }, t('aucunRapport')), l.map((r) => h('div', { c: 'rap' }, h('span', { c: 'no' }, r.numero || '·'), h('span', { style: 'min-width:0' }, h('span', { c: 'coupe', style: 'font-size:17px;font-weight:600' }, r.titre), h('span', { c: 'pale' }, r.date)), h('span', { c: 'etq', style: `background:${(C[r.etat] || C.recu)[1]}` }, t((C[r.etat] || C.recu)[0])), r.numero ? h('button', { c: 'lien', style: 'align-self:center', clic: () => faire('ouvrir', { cle: r.url }) }, t('voirGithub')) : h('span')))),
    h('div', { c: 'ligne bas' }, h('button', { c: 'b or', clic: () => { S.quoi = S.avant = ''; aller('bug'); } }, t('autreBug'))));
};
P.reglages = () => {
  const r = E.reglages, j = jeu(), opt = (cle, on, k, off) => h('button', { c: 'opt' + (on ? ' on' : ''), role: 'switch', 'aria-checked': String(!!on), disabled: off, clic: () => faire('option', { cle, oui: !on }) }, h('span', {}, h('b', {}, t(k)), h('span', { c: 'pale' }, t(k + 'T'))), h('span', { c: 'inter' }, h('i')));
  const autres = (E.jeux || []).filter((x) => j && x !== j && x.progres);
  const sur = (k, texte, f, c, ...a) => h('button', { c: c, disabled: !j || !j.installe, clic: () => { if (S.sur !== k) { S.sur = k; dessiner(); } else { S.sur = ''; f(); } } }, t(S.sur === k ? 'confirmer' : texte, ...a));
  return h('div', { c: 'page' }, h('div', { c: 'col', style: 'gap:6px;max-width:760px;flex:1' }, h('h1', { style: 'margin-bottom:12px' }, t('reglages')), opt('auto', r.auto, 'oAuto'), opt('copie', r.copie, 'oCopie'), opt('pause', j && j.pause, 'oPause', !j || !j.installe),
    h('div', { c: 'outils', style: 'margin-top:18px' }, h('button', { c: 'b', disabled: !j, clic: () => faire('ouvrir', { cle: 'mod' }) }, t('oDossier')), h('button', { c: 'b', disabled: !j, clic: () => faire('ouvrir', { cle: 'journal' }) }, t('oJournal')), sur('retour', 'oRetour', () => lancer('retour'), 'b'), h('button', { c: 'b', clic: () => aller('installer') }, t('oChanger'))),
    autres.length > 0 && h('div', { c: 'boite', style: 'margin-top:18px' }, h('h3', {}, t('progresTitre')), h('p', { c: 'doux', style: 'font-size:15px' }, t('progresTexte')), autres.map((x) => sur('p' + x.dossier, 'progresBouton', async () => { if (await faire('progression', { jeu: x.dossier })) mot('progresFait'); }, 'b', x.nom, x.progres))),
    j && j.installe && !j.pause && h('div', { c: 'boite', style: 'margin-top:18px' }, h('h3', {}, t('sauveTitre')), h('p', { c: 'doux', style: 'font-size:15px' }, t('sauveTexte')),
      E.sauveAttente ? h('p', { style: 'font-weight:600;color:var(--or)' }, t('sauvePrete')) : h('div', { c: 'ligne', style: 'flex-wrap:wrap' }, sur('nouvelle', 'sauveNouvelle', () => sauve('nouvelle'), 'b or'), sur('zero', 'sauveZero', () => sauve('zero'), 'b rouge')),
      (E.sauves || []).length > 0 && h('h3', { style: 'margin-top:10px' }, t('sauveCote')), (E.sauves || []).map((x) => h('div', { c: 'ligne entre', style: 'flex-wrap:wrap' }, h('span', { c: 'doux' }, t('sauveDu', x.date)), h('span', { c: 'ligne' }, !E.sauveAttente && sur('r' + x.id, 'sauveReprendre', () => sauve('reprendre', x.id), 'b'), sur('s' + x.id, 'sauveSupprimer', () => sauve('supprimer', x.id), 'b rouge'))))),
    h('div', { c: 'ligne bas', style: 'gap:18px;padding-top:20px' }, sur('retirer', 'oRetirer', () => lancer('retirer'), 'b rouge'), h('span', { c: 'doux', style: 'font-size:15px' }, t('oReste')))));
};
P.credits = () => h('div', { c: 'page' }, h('div', {}, h('h1', {}, t('credits')), h('p', { c: 'doux', style: 'margin-top:6px;font-size:17px;max-width:760px' }, t('creditsT'))),
  h('div', { c: 'devs' }, h('img', { src: 'img/avatar.jpg', alt: '' }), h('div', {}, h('h2', {}, 'Vito98, Yasuyoshi & Claude (Anthropic)'), h('p', { c: 'doux' }, t('devs')))), don(),
  CREDITS.map((g) => h('section', { c: 'col', style: 'gap:10px' }, h('h2', {}, t(g[0])), h('div', { c: 'gens' }, g[1].map((x) => h('div', {}, h('b', {}, x[0]), x[1] && x[1] !== x[0] && h('div', { style: 'color:var(--or);font-weight:600' }, x[1]), h('p', { c: 'doux', style: 'font-size:15px' }, t(x[3])), x[2] && h('div', { c: 'pale' }, x[2][0] === '@' ? t(x[2].slice(1)) : x[2])))))),
  h('div', { c: 'ligne', style: 'flex-wrap:wrap' }, h('button', { c: 'b', clic: () => faire('ouvrir', { cle: 'licences' }) }, t('licences')), h('button', { c: 'b', clic: () => faire('ouvrir', { cle: 'github' }) }, t('siteMod'))), h('p', { c: 'pale' }, t('rockstar')));

const leBug = () => ({ sujet: SUJETS()[S.sujet], quoi: S.quoi, avant: S.avant });
const sauve = async (cle, nom) => { if (await faire('sauvegarde', { cle, nom })) mot(cle === 'supprimer' ? 'sauveEffacee' : 'sauvePrete'); };
const jouer = () => faire('jouer');
const lancer = async (q) => { const r = await faire(q); if (r) { ecran = 'progression'; dessiner(); suivreTache(); } };
const installer = () => lancer('installer');
let suivi = false;
async function suivreTache() {
  if (suivi) return; suivi = true;
  for (;;) {
    await new Promise((r) => setTimeout(r, 350));
    E = await api('etat');
    if (!E.tache || E.tache.finie) break;
    if (ecran === 'progression') dessiner();
  }
  suivi = false;
  if (ecran === 'progression' && E.tache && E.tache.code === 0) { dessiner(); setTimeout(() => { if (ecran === 'progression') aller('termine'); }, 700); } else dessiner();
}
async function controler() { if (!jeu()) return; const c = await api('verifier'); if (Array.isArray(c)) { S.controles = c; if (ecran === 'depannage') dessiner(); } }
async function suivre() { const r = await api('suivre'); if (r.reglages) { E = r; if (ecran === 'envoye') dessiner(); } }
async function envoyer() { if (!S.quoi.trim()) return mot('bugVide'); S.occupe = true; dessiner(); const r = await api('bug', { bug: leBug() }); S.occupe = false; if (r.erreur) { mot(r.erreur); return dessiner(); } S.envoi = r; E = await api('etat'); ecran = 'envoye'; dessiner(); }

function dessiner() {
  document.documentElement.lang = E.reglages.langue;
  const nav = document.getElementById('nav'), page = document.getElementById('page'), foc = document.activeElement && document.activeElement.id, haut = page.scrollTop, qui = PERE[ecran] || ecran;
  nav.replaceChildren(...NAV.map((n) => h('button', { c: n[0] === qui ? 'on' : '', 'aria-current': n[0] === qui ? 'page' : null, clic: () => aller(n[0] === 'installer' && E.tache && !E.tache.finie ? 'progression' : n[0]) }, ic(n[1]), t(n[0]))), h('button', { c: 'soutien', clic: () => { aller('credits'); } }, ic('M12 21C5 15 3 12 3 8.500A4.500 4.500 0 0 1 12 7a4.500 4.500 0 0 1 9 1.500C21 12 19 15 12 21z', 20, 2.2), t('donTitre')), h('div', { c: 'moi' }, h('img', { src: 'img/avatar.jpg', alt: '' }), h('div', {}, h('div', { style: 'font-weight:600' }, 'Vito98'), h('div', { style: 'color:var(--pale)' }, E.bundle ? t('version') + ' ' + E.bundle : 'Launcher ' + E.launcher))));
  page.replaceChildren(P[ecran]());
  page.scrollTop = haut;
  if (foc) { const e = document.getElementById(foc); if (e) e.focus(); }
}
(async () => {
  T = await (await fetch('textes.json')).json();
  E = await api('etat');
  dessiner();
  if (E.tache && !E.tache.finie) { ecran = 'progression'; suivreTache(); }
  setTimeout(async () => { if (ecran === 'accueil') { E = await api('etat'); dessiner(); } }, 4000); // la version en ligne arrive un peu après
})();
