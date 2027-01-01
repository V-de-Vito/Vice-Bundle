'use strict';
// L'interface du launcher. Tout ce qui touche au PC passe par le moteur (/api/...).
let T = {}, E = null, ecran = 'accueil', S = { appli: 0, q: 0, sujet: 1, quoi: '', avant: '', controles: null, trad: '', bilan: null, sur: '', apercu: '', envoi: null, occupe: false, pas: 1, menu: false, fiche: false, ver: 0 };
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
const vue = (n) => `img/${E && E.reglages.langue !== 'fr' && !/^j_(labo|taxi|combat)/.test(n) ? 'en/' : ''}${n}.jpg`; // les écrans des applis : français, ou anglais pour les autres langues
const mot = (k) => { const m = document.getElementById('mot'); m.textContent = T[k] ? t(k) : k; m.classList.add('la'); clearTimeout(minuteur); minuteur = setTimeout(() => m.classList.remove('la'), 5000); };
const jeu = () => (E.jeux || []).find((j) => j.dossier === E.reglages.jeu);
const aller = (e) => { ecran = e; if (e === 'bonus') api('bonus', { cle: 'voir' }).then(() => setTimeout(async () => { if (ecran === 'bonus') { E = await api('etat'); dessiner(); } }, 2500)); S.sur = ''; S.menu = false; if (e === 'installer') S.pas = 1; document.getElementById('page').scrollTop = 0; dessiner(); if (e === 'depannage') controler(); if (e === 'envoye' || e === 'bug') suivre(); };
const faire = async (q, d) => { const r = await api(q, d); if (r && r.erreur != null && !r.reglages) { if (r.erreur) mot(r.erreur); return null; } if (r && r.reglages) { E = r; dessiner(); } return r; };
const NEUF = (a, b) => { const x = (a || '0').split('.').map(Number), y = (b || '0').split('.').map(Number); for (let i = 0; i < 3; i++) if ((x[i] || 0) !== (y[i] || 0)) return (x[i] || 0) > (y[i] || 0); return false; };

const APPLIS = [['hub', 'Bundle Vice', '#ffb38a', '#4a1d2b', 'j_menu'], ['empire', 'Vice Empire', '#ff8a99', '#4b1526', 'j_labo'], ['imo', 'Vice Imo', '#7fe0b4', '#0e3d31'], ['auto', 'Vice Auto', '#ffb46b', '#4a2408'], ['garage', 'Vice Garage', '#8fc6ff', '#10304f'], ['casino', 'Casino', '#d0b0ff', '#33175c', 'j_combat'], ['jobs', 'Vice Jobs', '#ffd866', '#4a3706', 'j_taxi'], ['bourse', 'apBourse', '#6fe3a0', '#0c3a24'], ['crypto', 'Vice Crypto', '#ffda00', '#3b2f00']];
// Le journal des versions : [titre, clés]. Une nouvelle version s'ajoute en haut.
const VERSIONS = [
  { v: '3.0.2', nouveau: ['ga1', 'ga2', 'ga3', 'ga4', 'ga5', 'ga8', 'ga6', 'ga7', 'ga9'], corrige: ['gb1', 'gb4', 'gb2', 'gb3'], connu: ['gc3', 'gc2', 'gc1', 'fc3', 'dc2'] },
  { v: '3.0.1', nouveau: ['fa1', 'fa2', 'fa3'], corrige: ['fb1', 'fb5', 'fb6', 'fb7', 'fb2', 'fb3', 'fb4'], connu: ['fc3', 'fc2', 'fc1', 'dc2'] },
  { v: '3.0.0', nouveau: ['ea1', 'ea2', 'ea3', 'ea4', 'ea5', 'ea6', 'ea7', 'ea9', 'ea8'], corrige: ['eb1', 'eb2', 'eb3', 'eb4'], connu: ['ec1', 'dc2', 'x1', 'x2', 'x3', 'x4', 'x5'] },
  { v: '2.2.0', nouveau: ['da1', 'da2', 'da3', 'da4', 'da5', 'da6', 'da7', 'da8'], corrige: ['db1', 'db2', 'db3'], connu: ['dc1', 'dc2', 'x1', 'x2', 'x3', 'x4', 'x5'] },
  { v: '2.0.1', nouveau: ['m1', 'm2', 'm3', 'm4', 'm5', 'm6', 'm7'], corrige: ['c1', 'c2', 'c3', 'c4', 'c5', 'c6', 'c7', 'c8', 'c9', 'c10', 'c11'], connu: ['x1', 'x2', 'x3', 'x4', 'x5'] },
  { v: '2.0.0', nouveau: ['v1', 'v2', 'v3', 'v4', 'v5'] }];
const CREDITS = [
  ['gTrad', [['Русский', 'yukisleep', '', 'k26'], ['简体中文', 'GANK2022', '', 'k27'], ['Türkçe', 'Saempty', '', 'k28']]],
  ['gMoteur', [['VISE', 'letilav0', 'MIT', 'k1'], ['Kerosene', 'ACDevkit', 'MIT', 'k2'], ['No Restricted Areas', 'artinMirzay, ACDevkit, fxceless', 'MIT', 'k35'], ['ViceHook', 'Ethan Aldrich', 'MIT', 'k3'], ['Luau', 'Roblox, Lua.org', 'MIT', 'k4']]],
  ['gApplis', [['Vice Drugs', 'Sylvester, Vito98', 'CC BY-NC 4.0', 'k5'], ['Vice Imo', 'Yasuyoshi, Vito98', 'MIT', 'k6'], ['Vice Crypto', 'Yasuyoshi', '', 'k31'], ['Vice Living', 'pictoe', '', 'k7'], ['AUTOVice', 'GusM', '', 'k8'], ["Vente d'armes 2.35", 'THUOT', 'CC BY-NC 4.0', 'k9'], ['Bank Heist Mod 1.0.4', 'SIEMIPIER', 'MIT', 'k10'], ['phone-kit', 'dazacode', 'MIT, Apache 2.0', 'k11'], ['vise-trailer', 'bagelshootingvertigo', '', 'k11'], ['Palmshift', 'Piixell', '', 'k11'], ['x3GPS 0.4.0', 'Alexr03', 'MIT', 'k32'], ['NO RUBBERBANDING 1.0.3', 'Hotline', 'MIT', 'k33'], ['Fair Races', 'Glenn McClelland', 'MIT', 'k34'], ['Pump & Dump', '', '', 'k12']]],
  ['gJeux', [['VC Network', 'ADR821', 'GPL 3.0', 'k13'], ['PandaMart', 'Leering', 'MIT', 'k13'], ['Tee Time 0.7.5', 'Vadim Pavliukevich', '', 'k14'], ['Fight Club VI', 'eyedeuh', '', 'k15']]],
  ['gDonnees', [['GTA VI Landmarks Data', 'gtadb.org', 'CC BY 4.0', 'k16'], ['Open All Interiors', 'AvixWinner', '', 'k17'], ['rage.tools', 'rage.tools', '', 'k17'], ['GTA VI Data Dumps', 'DurtyFree', '', 'k18'], ['Open GTA 6 Map', 'fbritoferreira', 'CC BY 4.0', 'k19']]],
  ['gVisuel', [['Lucide', 'Lucide', 'ISC', 'k20'], ['Phosphor', 'Phosphor', 'MIT', 'k21'], ['Barlow', 'Jeremy Tribby', 'OFL 1.1', 'k22'], ['Manrope', 'The Manrope Project Authors', 'OFL 1.1', 'k22'], ['Inter', 'Rasmus Andersson', 'OFL 1.1', 'k22'], ['Fira Sans', 'Carrois Corporate, Mozilla', 'OFL 1.1', 'k29'], ['Noto Sans SC', 'Adobe, Google', 'OFL 1.1', 'k30'], ['Eadweard Muybridge', '', '@domaine', 'k23'], ['MakeHuman, MPFB', 'Carnegie Mellon University', 'CC0', 'k24'], ['go-webview2', 'jchv', 'MIT', 'k25']]]];
const NAV = [['accueil', 'accueil'], ['decouvrir', 'decouvrir'], ['nouveautes', 'nouv'], ['bonus', 'bonus'], ['depannage', 'aide']];
const ONGLETS = ['depannage', 'bug', 'traduire', 'credits']; // les pages de l'aide
const PERE = { progression: 'accueil', termine: 'accueil', installer: 'accueil', envoye: 'depannage', bug: 'depannage', traduire: 'depannage', credits: 'depannage' };
const COEUR = 'M12 21C5 15 3 12 3 8.500A4.500 4.500 0 0 1 12 7a4.500 4.500 0 0 1 9 1.500C21 12 19 15 12 21z', DROITE = 'M9 5l7 7-7 7', GAUCHE = 'M15 5l-7 7 7 7', PLUS = 'M12 5v14M5 12h14', LUNE = 'M20 14.500A8.500 8.500 0 0 1 9.500 4a8.500 8.500 0 1 0 10.500 10.500z', SOLEIL = 'M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8M12 2v2M12 20v2M2 12h2M20 12h2M5 5l1.500 1.500M17.500 17.500L19 19M19 5l-1.500 1.500M6.500 17.500L5 19';
const onglets = () => h('div', { c: 'onglets' }, ONGLETS.map((k) => h('button', { c: k === (ecran === 'envoye' ? 'bug' : ecran) ? 'on' : '', 'data-p': k, clic: () => aller(k) }, t(k))));

// L'appel aux retours : en grand (page Mises à jour) ou en une bande (accueil, fin d'installation).
const BULLE = 'M4 4h16v12H9l-5 5zM12 7v4M12 13v.01';
const versBug = () => aller('bug');
const appel = () => h('div', { c: 'appel' }, h('div', { c: 'col', style: 'gap:12px' }, h('h2', {}, t('retTitre')), h('p', {}, t('retTexte')), h('p', { c: 'fort' }, t('retFort')), h('button', { c: 'b gros sombre', clic: versBug }, ic(BULLE, 22, 2.4), t('bug'))),
  h('div', { c: 'aide' }, h('h3', {}, t('retAide')), [1, 2, 3, 4].map((i) => h('div', { c: 'ligne', style: 'align-items:flex-start' }, h('span', { c: 'n' }, i), t('ret' + i))), h('p', { style: 'font-size:15px' }, t('retJoint'))));
const bande = (court) => h('div', { c: 'bande' }, ic(BULLE, 26, 2.2), h('div', { style: 'flex:1;min-width:200px' }, h('b', {}, t('retTitre')), h('span', {}, court ? t('retCourt') : t('retFort') + ' ' + t('retCourt'))), h('button', { c: 'b sombre', clic: versBug }, t('bug')));

// Le don : volontaire, il ne débloque rien.
const don = () => h('section', { c: 'don' }, ic('M12 21C5 15 3 12 3 8.500A4.500 4.500 0 0 1 12 7a4.500 4.500 0 0 1 9 1.500C21 12 19 15 12 21z', 34, 2.2), h('div', { style: 'flex:1;min-width:0' }, h('h2', {}, t('donTitre')), h('p', { c: 'doux' }, t('donTexte')), h('p', { c: 'pale' }, t('donMerci'))), h('button', { c: 'b or', style: 'white-space:nowrap', clic: () => faire('ouvrir', { cle: 'don' }) }, t('donBouton')));

const COTE = h('div', { c: 'cote' }, h('img', { alt: '' })); // toujours le même, pour ne pas clignoter
const P = {};
P.nouveautes = () => {
  const liste = (titre, l, d, coul) => l && h('div', { c: 'col', style: 'gap:9px' }, h('h3', { style: 'color:' + coul }, t(titre)), l.map((k) => h('div', { c: 'point' }, h('span', { style: 'color:' + coul }, ic(d, 18, 2.8)), h('span', {}, t(k)))));
  return h('div', { c: 'page' }, h('div', {}, h('h1', {}, t('nouv')), h('p', { c: 'intro' }, t('majIntro'))),
    VERSIONS.map((x, i) => { const la = S.ver === i; return h('section', { c: 'boite ver' }, h('button', { c: 'tv', 'aria-expanded': String(la), clic: () => { S.ver = la ? -1 : i; dessiner(); } }, h('h2', {}, t('majAvant', x.v)), E.bundle === x.v && h('span', { c: 'etq', }, t('dejaInstalleIci')), ic(la ? 'M5 12h14' : PLUS, 20, 2.6)),
      la && (x.corrige ? h('div', { c: 'deux2' }, h('div', { c: 'col', style: 'gap:20px' }, liste('majNouveau', x.nouveau, PLUS, 'var(--accent)'), liste('majConnu', x.connu, NON, 'var(--orange)')), liste('majCorrige', x.corrige, OK, 'var(--vert)')) : liste('majNouveau', x.nouveau, PLUS, 'var(--accent)'))); }),
    h('p', { c: 'rappel' }, ic('M6 8a6 6 0 0 1 12 0c0 7 3 8 3 8H3s3-1 3-8M10 20h4', 20, 2.2), h('span', {}, t('rappel'))), appel(), don());
};
P.accueil = () => {
  const j = jeu(), neuf = j && j.installe && j.version && (NEUF(E.enligne, j.version) || NEUF(E.bundle, j.version));
  const v = NEUF(E.enligne, E.bundle) ? E.enligne : E.bundle, la = j && j.installe && !j.pause;
  const titre = !la ? 'Bundle Vice' : t(neuf ? 'majPrete' : 'pretJouer'), phrase = !j ? t('eAucun') : j.pause ? t('ePause') : !j.installe ? t('phrase') : neuf ? t('majPreteT', j.nom, v) : t('pretJouerT', j.version || E.bundle, j.nom);
  const vers = (c, k) => h('button', { c, 'data-p': 'installer', clic: () => aller('installer') }, t(k));
  return h('div', { c: 'plein' }, E.redemarrer && h('div', { c: 'avis' }, t('relance')), h('div', { c: 'acc' },
    h('div', { c: 'tete' }, h('h1', { c: titre.length > 12 ? 'long' : '' }, titre), h('p', { c: 'phrase' }, phrase),
      h('div', { c: 'ligne', style: 'padding-top:8px;flex-wrap:wrap' }, !j || !j.installe ? vers('b gros corail', 'installer') : neuf ? h('button', { c: 'b gros corail', clic: installer }, t('mettreAJour')) : h('button', { c: 'b gros corail', clic: jouer }, t('jouer')),
        j && j.installe && neuf && h('button', { c: 'b clair', clic: jouer }, t('jouer')), j && j.installe && vers('b clair', 'installerReparer'))),
    j && j.installe ? h('button', { c: 'actu', clic: () => { S.ver = 0; aller('nouveautes'); } }, h('img', { src: vue('empire2'), alt: '' }), h('span', { style: 'flex:1;min-width:0' }, h('b', {}, t('actu')), h('span', { c: 'doux' }, t('actuT'))), h('span', { c: 'v' }, t('voirCourt')))
      : h('div', { c: 'etapes' }, [['e1', () => aller('installer')], ['e2', null], ['e3', () => { S.appli = 0; S.fiche = true; aller('decouvrir'); }]].map((x, i) => h(x[1] ? 'button' : 'div', { c: 'et', clic: x[1] }, h('span', { c: 'num' }, i + 1), h('span', { c: 'c' }, h('b', {}, t(x[0])), h('span', { c: 'doux' }, t(x[0] + 't'))))))));
};
P.installer = () => {
  const j = jeu(), r = E.reglages, cases = [['Bundle Vice', 'pBundle', true], ['VISE', 'pVise', true], ['Kerosene', 'pKero', r.kerosene, 'kerosene'], [t('pPhotosNom'), 'pPhotos', r.photos, 'photos']], deux = S.pas === 2 && j;
  const quoi = t(j && j.installe ? (j.version && NEUF(NEUF(E.enligne, E.bundle) ? E.enligne : E.bundle, j.version) ? 'mettreAJour' : 'reinstaller') : 'installer');
  const un = () => [h('div', { c: 'col', style: 'gap:12px' }, (E.jeux || []).map((x) => h('button', { c: 'jeu' + (x === j ? ' on' : ''), 'aria-pressed': String(x === j), title: x.dossier, clic: () => faire('jeu', { jeu: x.dossier }) }, h('span', { c: 'rond' }), h('span', { c: 'c' }, h('span', { c: 'nom' }, nomJeu(x)), h('span', { c: 'dit' }, t('lx_' + x.sorte)), h('span', { c: 'pale coupe' }, x.court)), h('span', { c: 'etat' }, x.pause ? t('enPause') : x.installe ? t('dejaInstalle') + (x.version ? ' ' + x.version : '') : t('trouve'))))),
    h('div', { c: 'ligne', style: 'gap:28px;flex-wrap:wrap' }, h('button', { c: 'lien', clic: () => faire('dossier') }, t((E.jeux || []).length ? 'pasLa' : 'autreDossier')), h('button', { c: 'lien', clic: () => faire('chercher') }, t('chercherEncore'))),
    h('div', { c: 'note', id: 'avant' }, ic('M12 3L2 20h20zM12 10v4M12 17v.01', 26, 2.2), h('div', { style: 'flex:1;min-width:0' }, h('b', {}, t('avTitre')), h('span', {}, t('avTexte')))),
    h('div', { c: 'pied' }, h('button', { c: 'b or gros', id: 'suite', disabled: !j, clic: () => { S.pas = 2; document.getElementById('page').scrollTop = 0; dessiner(); } }, t('continuer')), h('span', { c: 'doux' }, t('instIntro')))];
  const suite = () => [h('div', { c: 'quatre' }, Object.keys(LG).map((g) => h('button', { c: g === r.langueMod ? 'on' : '', 'aria-pressed': String(g === r.langueMod), clic: () => faire('langue', { mod: g }) }, LG[g]))),
    h('button', { c: 'lien', id: 'avance', 'aria-expanded': String(!!S.avance), clic: () => { S.avance = !S.avance; dessiner(); } }, t('avance')), S.avance && h('div', { c: 'boite' }, h('h3', {}, t('quoi')), cases.map((c) => h(c[3] ? 'button' : 'div', { c: 'case', role: c[3] ? 'checkbox' : null, 'aria-checked': c[3] ? String(!!c[2]) : null, clic: c[3] ? () => faire('option', { cle: c[3], oui: !c[2] }) : null }, h('span', { c: 'k' + (c[2] ? ' on' : '') }, c[2] && ic(OK, 16, 3.4, '#fff3e2')), h('span', {}, h('b', {}, c[0]), h('span', { c: 'pale' }, t(c[1])))))),
    h('div', { c: 'pied' }, h('button', { c: 'b corail gros', id: 'go', clic: installer }, quoi), h('button', { c: 'b', style: 'min-height:62px', clic: () => { S.pas = 1; dessiner(); } }, t('retour')), h('span', { c: 'doux' }, t('instSur', j.nom)))];
  return h('div', { c: 'inst' }, h('div', { c: 'page' }, h('div', {}, h('p', { c: 'haut-e' }, t('etapeN', deux ? 2 : 1)), h('h1', { style: 'margin-top:4px' }, t(deux ? 'quelleLangue' : 'quelLanceur')), h('p', { c: 'intro' }, t(deux ? 'quelleLangueT' : (E.jeux || []).length ? 'quelLanceurT' : 'aucunJeu'))), deux ? suite() : un()), COTE);
};
P.progression = () => {
  const x = E.tache || { pct: 0, etape: 0, journal: [] }, rate = x.finie && x.code !== 0, as = [['as1', 'empire1'], ['as2', 'garage1'], ['as3', 'jobs1']][Math.min(2, Math.floor(x.pct / 34))];
  if (rate) return h('div', { c: 'page' }, h('div', {}, h('h1', {}, t('rate')), h('p', { c: 'doux', style: 'margin-top:8px;font-size:17px;max-width:720px' }, x.code === 3 ? t('jeuOuvert') : t('rateAide'))), h('div', { c: 'journal', style: 'flex:1' }, x.journal.slice(-14).map((l) => h('div', {}, l))), h('div', { c: 'ligne' }, h('button', { c: 'b corail gros', clic: () => lancer(x.quoi) }, t('reessayer')), h('button', { c: 'b', style: 'min-height:62px', clic: () => { S.sujet = 0; aller('bug'); } }, t('bug'))));
  return h('div', { c: 'inst' }, h('div', { c: 'page', style: 'padding-top:44px' }, h('div', { c: 'ligne entre', style: 'align-items:flex-end' }, h('div', {}, h('h1', {}, t(x.quoi === 'retirer' ? 'retraitEnCours' : 'encours')), h('p', { c: 'intro' }, t('et' + Math.min(4, x.etape)) + '...')), h('div', { c: 'pct' }, x.pct + ' %')),
    h('div', { c: 'barre', role: 'progressbar', 'aria-valuenow': x.pct }, h('div', { style: `width:${x.pct}%` })),
    h('div', { c: 'col', style: 'gap:4px' }, [0, 1, 2, 3, 4].map((i) => h('div', { c: 'etape' + (i < x.etape || x.finie ? ' ok' : i === x.etape ? ' la' : '') }, h('span', { c: 'o' }, (i < x.etape || x.finie) && ic(OK, 14, 4, '#fff')), t('et' + i)))), h('span', { c: 'pale coupe' }, x.journal.slice(-1)[0] || ''),
    h('div', { c: 'astuce bas' }, h('img', { src: vue(as[1]), alt: '' }), h('div', {}, h('h3', {}, t(as[0])), h('p', { c: 'doux' }, t(as[0] + 't'))))), COTE);
};
P.termine = () => {
  const j = jeu() || {}, parti = E.tache && E.tache.quoi === 'retirer';
  const tete = (a, b) => h('div', { c: 'ligne', style: 'gap:18px' }, h('span', { c: 'rondok' }, ic(OK, 34, 3)), h('div', {}, h('h1', {}, a), h('p', { c: 'doux', style: 'margin-top:4px;font-size:17px' }, b)));
  if (parti) return h('div', { c: 'page' }, tete(t('retire'), t('retireTexte')), h('div', { c: 'ligne' }, h('button', { c: 'b or', clic: () => aller('accueil') }, t('retourAccueil'))));
  return h('div', { c: 'page' }, h('div', { c: 'deux', style: 'grid-template-columns:minmax(0,1fr) minmax(0,1fr)' }, h('div', { c: 'col', style: 'gap:20px' }, tete(t('pret'), t('pretTexte', j.version || E.bundle, j.nom)), h('h2', {}, t('premieres')), [1, 2, 3, 4].map((i) => h('div', { c: 'pas' }, h('span', { c: 'num' }, i), h('div', {}, h('h3', {}, t('d' + i)), h('p', { c: 'doux' }, t('d' + i + 't'))))), h('div', { c: 'ligne bas' }, h('button', { c: 'b corail gros', clic: jouer }, t('jouer')), h('button', { c: 'b', style: 'min-height:62px', clic: () => { S.fiche = false; aller('decouvrir'); } }, t('decouvrirMod'))), bande(true)), h('div', { c: 'photo-c' }, h('img', { c: 'photo', src: vue('j_tel2'), alt: '' }))));
};
P.decouvrir = () => {
  const ouvrir = (i) => { S.appli = i; S.fiche = true; document.getElementById('page').scrollTop = 0; dessiner(); };
  if (!S.fiche) {
    const grande = (img, k, i) => h('button', { c: 'grande', clic: () => ouvrir(i) }, h('img', { src: `img/${img}.jpg`, alt: '' }), h('span', {}, h('b', {}, t(k)), h('i', {}, t(k + 'T'))));
    return h('div', { c: 'page' }, h('div', {}, h('h1', {}, t('toutFaire')), h('p', { c: 'intro' }, t('toutFaireT'))), h('div', { c: 'grandes' }, grande('c_labo', 'gLabo', 1), grande('j_taxi', 'gTaxi', 6)),
      h('div', { c: 'tuiles' }, [1, 2, 3, 4, 5, 6, 7, 8].map((i) => h('button', { c: 'tuile', clic: () => ouvrir(i) }, h('img', { src: `img/ic_${APPLIS[i][0]}.png`, alt: '' }), h('span', {}, h('b', {}, t(APPLIS[i][1])), h('i', {}, t('c_' + APPLIS[i][0])))))),
      h('button', { c: 'note', style: 'align-items:center', clic: () => ouvrir(0) }, h('img', { src: 'img/ic_hub.png', alt: '', style: 'width:46px' }), h('span', { style: 'flex:1;min-width:0' }, h('b', {}, t('hubTitre')), t('hubTexte')), ic(DROITE, 22, 2.6)));
  }
  const a = APPLIS[S.appli], f = t('a_' + a[0]).split('|');
  return h('div', { c: 'page' }, h('div', { c: 'rang' }, h('button', { c: 'lien ligne', id: 'touteslesapplis', style: 'gap:6px', clic: () => { S.fiche = false; dessiner(); } }, ic(GAUCHE, 18, 2.8), t('retour')), APPLIS.map((x, i) => h('button', { c: 'ic' + (i === S.appli ? ' on' : ''), title: t(x[1]), 'aria-label': t(x[1]), clic: () => ouvrir(i) }, h('img', { src: `img/ic_${x[0]}.png`, alt: '' })))),
    h('div', { c: 'fiche' }, h('div', { c: 'col', style: 'gap:14px' }, h('h1', {}, t(a[1])), h('p', { c: 'intro', style: 'margin-top:0' }, f[0]), h('h2', { style: 'margin-top:8px' }, t('commencer')), [1, 2, 3].map((i) => h('div', { c: 'ligne', style: 'align-items:flex-start;font-size:17px' }, h('span', { c: 'n' }, i), h('span', { style: 'padding-top:3px' }, f[i]))), h('h2', { style: 'margin-top:8px' }, t('aussi')), [4, 5, 6].map((i) => h('span', { c: 'pt' }, ic(PLUS, 18, 2.8), f[i]))),
      h('div', { c: 'col', style: 'gap:16px' }, h('div', { c: 'ims', style: `background:linear-gradient(160deg,${a[2]},${a[3]} 85%)` }, h('img', { src: vue(a[0] + '1'), alt: '' }), h('img', { src: vue(a[0] + '2'), alt: '', style: 'margin-top:44px' })), a[4] && h('figure', {}, h('img', { src: vue(a[4]), alt: f[7] }), h('figcaption', {}, f[7])))));
};
P.traduire = () => {
  const pas = (n, a, b, ...c) => h('div', { c: 'pas' }, h('span', { c: 'num' }, n), h('div', {}, h('h3', {}, t(a)), b && h('p', { c: 'doux' }, t(b)), c));
  const nom = h('input', { id: 'langue', value: S.trad, maxlength: 40, placeholder: 'Italiano', 'aria-label': t('t1') }); nom.addEventListener('input', () => { S.trad = nom.value; });
  const b = S.bilan;
  return h('div', { c: 'page' }, onglets(), h('div', {}, h('h1', {}, t('tradTitre')), h('p', { c: 'intro' }, t('tradIntro'))),
    h('div', { c: 'deux' }, h('div', { c: 'col', style: 'gap:18px' },
      pas(1, 't1', null, h('div', { c: 'ligne', style: 'margin-top:8px' }, nom, h('button', { c: 'b or', style: 'white-space:nowrap', clic: async () => { const r = await api('traduire', { nom: S.trad }); if (r.erreur) mot(r.erreur); } }, t('t1b')))), pas(2, 't2', 't2t'),
      pas(3, 't3', 't3t', h('div', { c: 'ligne', style: 'margin-top:8px' }, h('button', { c: 'b', clic: async () => { const r = await api('controler', { nom: S.trad }); if (r.erreur) mot(r.erreur); else { S.bilan = r; dessiner(); } } }, t('t3b')), h('button', { c: 'b', clic: () => faire('ouvrir', { cle: 'traduction' }) }, t('t3ouvrir'))), b && h('p', { style: `margin-top:10px;font-weight:600;color:${b.fautes.length ? 'var(--orange)' : 'var(--vert)'}` }, b.fautes.length ? t('t3non', b.faits, b.total, b.fautes.length) : t('t3ok', b.faits, b.total)), b && b.fautes.length > 0 && h('div', { c: 'journal', style: 'margin-top:8px;max-height:130px' }, b.fautes.slice(0, 30).map((x) => h('div', {}, x)))),
      pas(4, 't4', 't4t', h('button', { c: 'b', style: 'margin-top:8px', clic: async () => { const r = await api('envoyerTraduction', { nom: S.trad }); if (r.erreur) mot(r.erreur); } }, t('t4b')))),
      h('div', { c: 'col', style: 'gap:14px' }, h('h3', {}, t('ressemble')), h('div', { c: 'journal', style: 'font-size:15px' }, h('div', {}, '[a1b2c3d]'), h('div', {}, 'EN: Not enough money'), h('div', { style: 'color:#ffc79a' }, 'TR: Non hai abbastanza soldi'), h('div', { style: 'margin-top:10px' }, '[9f4e0c2]'), h('div', {}, 'EN: Your car is ready at {1}'), h('div', { style: 'color:#ffc79a' }, 'TR: La tua auto è pronta a {1}')), h('h3', {}, t('savoir')), [['%s  %d  {1}  $', 'r1'], ['Vice Empire, BuckMe, Weed…', 'r2'], [t('r3n'), 'r3'], [t('r4n'), 'r4']].map((x) => h('div', {}, h('div', { style: 'font-weight:700' }, x[0]), h('div', { c: 'doux', style: 'font-size:15px' }, t(x[1])))))));
};
P.depannage = () => {
  const c = S.controles, mal = c && c.some((x) => !x.bon && x.nom !== 'cErreurs');
  return h('div', { c: 'page' }, onglets(), h('div', { c: 'deux' }, h('div', { c: 'col', style: 'gap:14px' }, h('div', {}, h('h1', {}, t('depannage')), h('p', { c: 'intro' }, t('depIntro'))), !jeu() && h('p', {}, t('aucunJeu')),
    (c || []).map((x) => h('div', { c: 'ctl' + (x.bon ? '' : ' non') }, h('span', { c: 'o' }, ic(x.bon ? OK : NON, 16, 3.4)), h('span', {}, h('b', {}, t(x.nom)), h('span', { c: 'pale' }, t(x.detail, x.n))))),
    h('div', { c: 'ligne bas', style: 'flex-wrap:wrap' }, mal ? h('button', { c: 'b or', clic: installer }, t('reparer')) : h('button', { c: 'b or', disabled: !jeu(), clic: controler }, t('verifierEncore')), h('button', { c: 'b', clic: () => aller('bug') }, t('marchePas')))),
    h('div', { c: 'col', style: 'gap:8px' }, h('h2', { style: 'margin:6px 0 4px' }, t('faq')), [1, 2, 3, 4, 5].map((i) => h('div', { c: 'faq' }, h('button', { 'aria-expanded': String(S.q === i), clic: () => { S.q = S.q === i ? 0 : i; dessiner(); } }, h('span', {}, t('q' + i)), ic(S.q === i ? 'M5 12h14' : 'M12 5v14M5 12h14', 16, 3)), S.q === i && h('p', {}, t('q' + i + 'r')))))));
};
const SUJETS = () => [t('sInstall'), 'Vice Empire', 'Vice Imo', 'Vice Auto', 'Vice Garage', 'Casino', 'Vice Jobs', t('apBourse'), 'Vice Crypto', t('sAutre')];
P.bug = () => {
  const j = jeu() || {}, quoi = h('textarea', { id: 'quoi', rows: 4, maxlength: 4000, placeholder: t('exQuoi') }), avant = h('input', { id: 'avant', maxlength: 500, placeholder: t('exAvant') }); quoi.value = S.quoi; avant.value = S.avant;
  quoi.addEventListener('input', () => { S.quoi = quoi.value; }); avant.addEventListener('input', () => { S.avant = avant.value; });
  return h('div', { c: 'page' }, onglets(), h('div', {}, h('h1', {}, t('bug')), h('p', { c: 'intro' }, t('bugIntro')), h('p', { style: 'margin-top:6px;font-weight:600;color:var(--accent)' }, t('retFort') + ' ' + t('retCourt'))),
    h('div', { c: 'deux' }, h('div', { c: 'col', style: 'gap:10px' }, h('h3', {}, t('bugOu')), h('div', { c: 'puces' }, SUJETS().map((n, i) => h('button', { c: i === S.sujet ? 'on' : '', 'aria-pressed': String(i === S.sujet), clic: () => { S.sujet = i; dessiner(); } }, n))), h('label', { for: 'quoi', style: 'font-size:18px;font-weight:700;margin-top:6px' }, t('bugQuoi')), quoi, h('label', { for: 'avant', style: 'font-size:18px;font-weight:700' }, t('bugAvant')), avant),
      h('div', { c: 'boite' }, h('h3', {}, t('joint')), [['Bundle', j.version || E.bundle], ['Launcher', j.nom], ['VISE', j.vise], [t('jJournal'), t('jDerniere')], [t('jMods'), t('jNoms')]].map((x) => h('div', { c: 'ligne entre' }, h('span', { c: 'doux' }, x[0]), h('b', { style: 'font-weight:600' }, x[1] || '-'))), h('p', { c: 'doux', style: 'font-size:15px' }, t('vieprivee')), h('button', { c: 'lien', clic: async () => { S.apercu = S.apercu ? '' : (await api('apercu', { bug: leBug() })).texte; dessiner(); } }, t(S.apercu ? 'cacher' : 'voir')), S.apercu && h('div', { c: 'journal', style: 'font-size:12px;white-space:pre-wrap;height:230px' }, S.apercu.slice(0, 200000)))),
    h('div', { c: 'ligne entre', style: 'gap:24px' }, h('span', { c: 'doux', style: 'font-size:15px' }, t(E.relais ? 'public' : 'publicPage')), h('button', { c: 'b corail gros', style: 'white-space:nowrap', disabled: S.occupe || !jeu(), clic: envoyer }, t(S.occupe ? 'envoiEnCours' : 'envoyer'))),
    (E.reglages.rapports || []).length > 0 && h('button', { c: 'lien', clic: () => { S.envoi = null; aller('envoye'); } }, t('tesRapports')));
};
P.envoye = () => {
  const e = S.envoi, l = E.reglages.rapports || [], C = { recu: ['recu', '#cfe0f2'], page: ['page', '#f3dcc0'], corrige: ['corrige', '#cfe6d2'], ferme: ['ferme', '#e6d6ca'] };
  return h('div', { c: 'page' }, onglets(), e && h('div', { c: 'ligne', style: 'gap:20px' }, h('span', { c: 'rondok', style: e.mode === 'page' ? 'background:var(--prune)' : '' }, ic('M22 2L11 13M22 2l-7 20-4-9-9-4z', 32, 2.6)), h('div', {}, h('h1', {}, t(e.mode === 'direct' ? 'merci' : 'presque')), h('p', { c: 'doux', style: 'margin-top:6px;font-size:18px;max-width:680px' }, e.mode === 'direct' ? t('merciN', e.numero) : t('presqueT')))),
    h('h2', {}, t('tesRapports')), h('div', { c: 'col', style: 'gap:10px' }, !l.length && h('p', { c: 'doux' }, t('aucunRapport')), l.map((r) => h('div', { c: 'rap' }, h('span', { c: 'no' }, r.numero || '·'), h('span', { style: 'min-width:0' }, h('span', { c: 'coupe', style: 'font-size:17px;font-weight:600' }, r.titre), h('span', { c: 'pale' }, r.date)), h('span', { c: 'etq', style: `background:${(C[r.etat] || C.recu)[1]}` }, t((C[r.etat] || C.recu)[0])), r.numero ? h('button', { c: 'lien', style: 'align-self:center', clic: () => faire('ouvrir', { cle: r.url }) }, t('voirGithub')) : h('span')))),
    h('div', { c: 'ligne bas' }, h('button', { c: 'b or', clic: () => { S.quoi = S.avant = ''; aller('bug'); } }, t('autreBug'))));
};
P.reglages = () => {
  const r = E.reglages, j = jeu(), opt = (cle, on, k, off) => h('button', { c: 'opt' + (on ? ' on' : ''), role: 'switch', 'aria-checked': String(!!on), disabled: off, clic: () => faire('option', { cle, oui: !on }) }, h('span', {}, h('b', {}, t(k)), h('span', { c: 'pale' }, t(k + 'T'))), h('span', { c: 'inter' }, h('i')));
  const autres = (E.jeux || []).filter((x) => j && x !== j && x.progres);
  const sur = (k, texte, f, c, ...a) => h('button', { c: c, disabled: !j || !j.installe, clic: () => { if (S.sur !== k) { S.sur = k; dessiner(); } else { S.sur = ''; f(); } } }, t(S.sur === k ? 'confirmer' : texte, ...a));
  return h('div', { c: 'page' }, h('div', { c: 'col', style: 'gap:6px;max-width:760px;flex:1' }, h('h1', { style: 'margin-bottom:12px' }, t('reglages')), opt('auto', r.auto, 'oAuto'), opt('copie', r.copie, 'oCopie'), opt('pause', j && j.pause, 'oPause', !j || !j.installe), opt('sombre', r.sombre, 'oSombre'),
    h('div', { c: 'outils', style: 'margin-top:18px' }, h('button', { c: 'b', disabled: !j, clic: () => faire('ouvrir', { cle: 'mod' }) }, t('oDossier')), h('button', { c: 'b', disabled: !j, clic: () => faire('ouvrir', { cle: 'journal' }) }, t('oJournal')), sur('retour', 'oRetour', () => lancer('retour'), 'b'), h('button', { c: 'b', clic: () => aller('installer') }, t('oChanger'))),
    autres.length > 0 && h('div', { c: 'boite', style: 'margin-top:18px' }, h('h3', {}, t('progresTitre')), h('p', { c: 'doux', style: 'font-size:15px' }, t('progresTexte')), autres.map((x) => sur('p' + x.dossier, 'progresBouton', async () => { if (await faire('progression', { jeu: x.dossier })) mot('progresFait'); }, 'b', x.nom, x.progres))),
    j && j.installe && !j.pause && h('div', { c: 'boite', style: 'margin-top:18px' }, h('h3', {}, t('sauveTitre')), h('p', { c: 'doux', style: 'font-size:15px' }, t('sauveTexte')),
      E.sauveAttente ? h('p', { style: 'font-weight:600;color:var(--accent)' }, t('sauvePrete')) : h('div', { c: 'ligne', style: 'flex-wrap:wrap' }, sur('nouvelle', 'sauveNouvelle', () => sauve('nouvelle'), 'b or'), sur('zero', 'sauveZero', () => sauve('zero'), 'b rouge')),
      (E.sauves || []).length > 0 && h('h3', { style: 'margin-top:10px' }, t('sauveCote')), (E.sauves || []).map((x) => h('div', { c: 'ligne entre', style: 'flex-wrap:wrap' }, h('span', { c: 'doux' }, t('sauveDu', x.date)), h('span', { c: 'ligne' }, !E.sauveAttente && sur('r' + x.id, 'sauveReprendre', () => sauve('reprendre', x.id), 'b'), sur('s' + x.id, 'sauveSupprimer', () => sauve('supprimer', x.id), 'b rouge'))))),
    h('div', { c: 'ligne bas', style: 'gap:18px;padding-top:20px' }, sur('retirer', 'oRetirer', () => lancer('retirer'), 'b rouge'), h('span', { c: 'doux', style: 'font-size:15px' }, t('oReste'))), h('p', { c: 'pale', style: 'margin-top:14px' }, 'Bundle Vice ' + (E.bundle || '') + ', launcher ' + E.launcher)));
};
P.credits = () => h('div', { c: 'page' }, onglets(), h('div', {}, h('h1', {}, t('credits')), h('p', { c: 'intro' }, t('creditsT'))),
  h('div', { c: 'devs' }, h('img', { src: 'img/avatar.jpg', alt: '' }), h('div', {}, h('h2', {}, 'Vito98, Yasuyoshi & Claude (Anthropic)'), h('p', { c: 'doux' }, t('devs')))), don(),
  CREDITS.map((g) => h('section', { c: 'col', style: 'gap:10px' }, h('h2', {}, t(g[0])), h('div', { c: 'gens' }, g[1].map((x) => h('div', {}, h('b', {}, x[0]), x[1] && x[1] !== x[0] && h('div', { style: 'color:var(--accent);font-weight:600' }, x[1]), h('p', { c: 'doux', style: 'font-size:15px' }, t(x[3])), x[2] && h('div', { c: 'pale' }, x[2][0] === '@' ? t(x[2].slice(1)) : x[2])))))),
  h('div', { c: 'ligne', style: 'flex-wrap:wrap' }, h('button', { c: 'b', clic: () => faire('ouvrir', { cle: 'licences' }) }, t('licences')), h('button', { c: 'b', clic: () => faire('ouvrir', { cle: 'github' }) }, t('siteMod'))), h('p', { c: 'pale' }, t('rockstar')));

// Les mods bonus : ceux d'autres auteurs, pris sur leur page GitHub. Installer, mettre à jour ou retirer en un clic.
P.bonus = () => {
  const L = E.jeux || [], x = E.tache, occupe = x && !x.finie && x.quoi === 'bonus'; S.ou = S.ou || {};
  const carte = (b) => {
    const j = L.find((y) => y.dossier === S.ou[b.id]) || jeu() || L[0], la = j ? b.installe[j.dossier] || '' : '', plug = b.sorte === 'plugins';
    const neuf = la && b.enligne && NEUF(b.enligne, la), sans = !j || plug && !j.vise, sur = 'x' + b.id;
    return h('section', { c: 'boite' }, h('div', { c: 'ligne entre', style: 'flex-wrap:wrap' }, h('div', { style: 'min-width:0' }, h('h2', {}, b.nom), h('span', { c: 'pale' }, t('bonusDe', b.auteur) + (b.licence ? ' · ' + b.licence : ''))),
      h('span', { c: 'etq', style: neuf ? 'background:var(--orange);color:var(--sur)' : la ? '' : 'background:var(--barre);color:var(--prune)' }, neuf ? t('bonusNeuf', b.enligne) : la ? t(plug ? 'bonusInstalle' : 'bonusOuvertLe', la) : t('bonusPas'))),
      h('p', { c: 'doux' }, t('bx_' + b.id)),
      L.length > 0 && h('div', { c: 'col', style: 'gap:8px' }, h('b', { style: 'font-size:15px' }, t('bonusSur')), h('div', { c: 'puces', role: 'group', 'aria-label': t('bonusSur') }, L.map((y) => h('button', { c: y === j ? 'on' : '', 'aria-pressed': String(y === j), title: y.dossier, disabled: occupe, clic: () => { S.ou[b.id] = y.dossier; S.sur = ''; dessiner(); } }, nomJeu(y) + (b.installe[y.dossier] ? ' ✓' : ''))))),
      !plug && j && h('p', { c: 'pale', style: 'font-size:15px' }, t('bonusSien', nomJeu(j))),
      h('div', { c: 'ligne', style: 'flex-wrap:wrap' },
        h('button', { c: 'b or', disabled: occupe || sans, clic: () => bonus('installer', b.id, j.dossier) }, t(!la ? 'installer' : neuf ? 'mettreAJour' : plug ? 'reinstaller' : 'bonusRouvrir')),
        la && h('button', { c: 'b', disabled: occupe, clic: () => { if (S.sur !== sur) { S.sur = sur; dessiner(); } else { S.sur = ''; bonus('retirer', b.id, j.dossier); } } }, t(S.sur === sur ? 'confirmer' : 'bonusRetirer')),
        h('button', { c: 'lien', clic: () => faire('bonus', { cle: 'page', nom: b.id }) }, t('bonusPage'))),
      j && plug && !j.vise && h('p', { c: 'pale', style: 'font-size:15px' }, t('bonusSansVise')));
  };
  return h('div', { c: 'page' }, h('div', {}, h('h1', {}, t('bonus')), h('p', { c: 'intro' }, t('bonusIntro'))), !L.length && h('p', {}, t('aucunJeu')),
    occupe && h('div', { c: 'col', style: 'gap:8px' }, h('div', { c: 'barre', role: 'progressbar', 'aria-valuenow': x.pct }, h('div', { style: `width:${x.pct}%` })), h('span', { c: 'pale coupe' }, x.journal.slice(-1)[0] || '')),
    h('div', { c: 'deux2' }, (E.bonus || []).map(carte)),
    h('p', { c: 'rappel' }, ic('M12 3L2 20h20zM12 10v4M12 17v.01', 20, 2.2), h('span', {}, t('bonusAvert'))));
};

const leBug = () => ({ sujet: SUJETS()[S.sujet], quoi: S.quoi, avant: S.avant });
const sauve = async (cle, nom) => { if (await faire('sauvegarde', { cle, nom })) mot(cle === 'supprimer' ? 'sauveEffacee' : 'sauvePrete'); };
const nomJeu = (x) => x.sorte === 'vodkac' ? 'VODKA Continued' : x.nom;
const jouer = () => faire('jouer');
const enCours = () => E.tache && !E.tache.finie && E.tache.quoi !== 'bonus';
const bonus = async (cle, nom, jeu) => { const r = await faire('bonus', { cle, nom, jeu }); if (r && (cle === 'installer' || cle === 'retirer')) suivreTache(); };
const lancer = async (q) => { const r = await faire(q); if (r) { ecran = 'progression'; dessiner(); suivreTache(); } };
const installer = () => lancer('installer');
let suivi = false;
async function suivreTache() {
  if (suivi) return; suivi = true;
  for (;;) {
    await new Promise((r) => setTimeout(r, 350));
    E = await api('etat');
    if (!E.tache || E.tache.finie) break;
    if (ecran === 'progression' || ecran === 'bonus') dessiner();
  }
  suivi = false;
  if (ecran === 'bonus') { if (E.tache && E.tache.message) mot(E.tache.message); dessiner(); } else if (ecran === 'progression' && E.tache && E.tache.code === 0) { dessiner(); setTimeout(() => { if (ecran === 'progression') aller('termine'); }, 700); } else dessiner();
}
async function controler() { if (!jeu()) return; const c = await api('verifier'); if (Array.isArray(c)) { S.controles = c; if (ecran === 'depannage') dessiner(); } }
async function suivre() { const r = await api('suivre'); if (r.reglages) { E = r; if (ecran === 'envoye') dessiner(); } }
async function envoyer() { if (!S.quoi.trim()) return mot('bugVide'); S.occupe = true; dessiner(); const r = await api('bug', { bug: leBug() }); S.occupe = false; if (r.erreur) { mot(r.erreur); return dessiner(); } S.envoi = r; E = await api('etat'); ecran = 'envoye'; dessiner(); }

function dessiner() {
  document.documentElement.lang = E.reglages.langue;
  const nuit = !!E.reglages.sombre, dessin = (e, n) => { const f = `img/${n}${nuit ? '-nuit' : ''}.svg`; if (e.getAttribute('src') !== f) e.setAttribute('src', f); };
  document.documentElement.classList.toggle('nuit', nuit); dessin(document.getElementById('decor'), 'scene'); dessin(COTE.firstChild, 'cote');
  const nav = document.getElementById('nav'), page = document.getElementById('page'), foc = document.activeElement && document.activeElement.id, haut = page.scrollTop, qui = PERE[ecran] || ecran;
  document.body.classList.toggle('mer', ecran === 'accueil');
  const lien = (k, texte, ...x) => h('button', { c: 'l' + (k === qui ? ' on' : ''), 'data-p': k, 'aria-current': k === qui ? 'page' : null, clic: () => { if (k === 'decouvrir') S.fiche = false; aller(k === 'accueil' && enCours() ? 'progression' : k); } }, x, texte && t(texte));
  nav.replaceChildren(h('button', { c: 'logo', 'aria-label': t('accueil'), clic: () => aller(enCours() ? 'progression' : 'accueil') }, h('img', { src: 'img/ic_hub.png', alt: '' }), h('span', {}, 'Bundle Vice')), ...NAV.map((n) => lien(n[0], n[1])),
    h('div', { c: 'fin' }, h('button', { c: 'l', title: t('donTitre'), 'aria-label': t('donTitre'), clic: () => aller('credits') }, ic(COEUR, 20, 2.3)), h('button', { c: 'l', id: 'nuit', title: t('oSombre'), 'aria-label': t('oSombre'), 'aria-pressed': String(nuit), clic: () => faire('option', { cle: 'sombre', oui: !nuit }) }, ic(nuit ? SOLEIL : LUNE, 20, 2.3)), h('button', { c: 'l', id: 'langueLauncher', 'aria-expanded': String(S.menu), 'aria-label': t('langueLauncher'), clic: () => { S.menu = !S.menu; dessiner(); } }, LG[E.reglages.langue], ic('M6 9l6 6 6-6', 16, 2.8)), lien('reglages', 'reglages')),
    ...(S.menu ? [h('div', { c: 'langues', role: 'group', 'aria-label': t('langueLauncher') }, Object.keys(LG).map((g) => h('button', { c: g === E.reglages.langue ? 'on' : '', 'aria-pressed': String(g === E.reglages.langue), clic: () => { S.menu = false; faire('langue', { langue: g }); } }, LG[g])), h('button', { c: 'plus', clic: () => aller('traduire') }, ic(PLUS, 18, 3), t('ajouterLangue')))] : []));
  page.replaceChildren(P[ecran]());
  page.scrollTop = haut;
  if (foc) { const e = document.getElementById(foc); if (e) e.focus(); }
}
// Le menu des langues se ferme d'un clic à côté ou avec Échap.
const fermer = () => { S.menu = false; const m = document.querySelector('.langues'); if (m) m.remove(); };
addEventListener('pointerdown', (e) => { if (S.menu && !e.target.closest('.langues, #langueLauncher')) fermer(); });
addEventListener('keydown', (e) => { if (S.menu && e.key === 'Escape') fermer(); });
(async () => {
  T = await (await fetch('textes.json')).json();
  E = await api('etat');
  dessiner();
  if (enCours()) { ecran = 'progression'; suivreTache(); }
  setTimeout(async () => { if (ecran === 'accueil') { E = await api('etat'); dessiner(); } }, 4000); // la version en ligne arrive un peu après
})();
