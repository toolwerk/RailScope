"""Export the route data of our TS build as GeoJSON (WGS84) for RailScope.
Example only: it depends on the author's route build pipeline (serzlib, trackpts, geo, water, OSM extracts), which is
not part of this repository. Write your own exporter for your route – the file format is in routes/README.md.
usage: export_tsc_route.py NETDIR OUTDIR [LOD2_JSON]
layers: tracks, roads, buildings, platforms, ponds, masts, crossings, markers, axis (km stations of 5253)"""
import json, math, os, pickle, sys
import numpy as np
import serzlib as S, trackpts, geo, water
from scipy.spatial import cKDTree

NET, OUT = sys.argv[1], sys.argv[2]
os.makedirs(OUT, exist_ok=True)

# ---------- UTM32 -> WGS84 (Krueger series, inverse)
_a = 6378137.0; _f = 1 / 298.257223563; _k0 = 0.9996; _n = _f / (2 - _f)
_A = _a / (1 + _n) * (1 + _n**2 / 4 + _n**4 / 64)
_be = [None, _n/2 - 2*_n**2/3 + 37*_n**3/96, _n**2/48 + _n**3/15, 17*_n**3/480]
_de = [None, 2*_n - 2*_n**2/3 - 2*_n**3, 7*_n**2/3 - 8*_n**3/5, 56*_n**3/15]
def utm_inv(E, N):
    xi = N / (_k0 * _A); eta = (E - 500000) / (_k0 * _A)
    xi_ = xi - sum(_be[j] * np.sin(2*j*xi) * np.cosh(2*j*eta) for j in (1, 2, 3))
    eta_ = eta - sum(_be[j] * np.cos(2*j*xi) * np.sinh(2*j*eta) for j in (1, 2, 3))
    chi = np.arcsin(np.sin(xi_) / np.cosh(eta_))
    phi = chi + sum(_de[j] * np.sin(2*j*chi) for j in (1, 2, 3))
    lam = np.radians(9.0) + np.arctan2(np.sinh(eta_), np.cos(xi_))
    return np.degrees(phi), np.degrees(lam)
def ll(xz):
    """local route coords (x east, z north) -> [[lon, lat], ...] rounded to ~1 cm"""
    xz = np.asarray(xz, float).reshape(-1, 2)
    la, lo = utm_inv(xz[:, 0] + geo.OFF_E, xz[:, 1] + geo.OFF_N)
    return [[round(float(a), 7), round(float(b), 7)] for a, b in zip(lo, la)]
# self-check against the forward transform
_t = geo.local(49.28, 10.77); _b = ll([_t])[0]
assert abs(_b[0] - 10.77) < 1e-7 and abs(_b[1] - 49.28) < 1e-7, _b

def fc(feats): return {'type': 'FeatureCollection', 'features': feats}
def line(xz, **p): return {'type': 'Feature', 'properties': p, 'geometry': {'type': 'LineString', 'coordinates': ll(xz)}}
def point(xz, **p): return {'type': 'Feature', 'properties': p, 'geometry': {'type': 'Point', 'coordinates': ll([xz])[0]}}
def poly(rings, **p): return {'type': 'Feature', 'properties': p, 'geometry': {'type': 'Polygon', 'coordinates': [ll(r) for r in rings]}}
def save(name, feats):
    json.dump(fc(feats), open(os.path.join(OUT, name + '.geojson'), 'w'), separators=(',', ':'))
    print(name, len(feats), '%.0f kB' % (os.path.getsize(os.path.join(OUT, name + '.geojson')) / 1024))

def el_pts(el, step=4.0):
    """road/loft element list (L, k, (x,z), heading) -> polyline"""
    pts = []
    for L, k, p, a in el:
        for u in np.arange(0, L + 1e-6, step):
            a2 = a + k * u
            if abs(k) < 1e-9: pts.append((p[0] + u * math.cos(a), p[1] + u * math.sin(a)))
            else: pts.append((p[0] + (math.sin(a2) - math.sin(a)) / k, p[1] + (-math.cos(a2) + math.cos(a)) / k))
    return pts

# ---------- tracks (one polyline per ribbon)
tp, _, _ = trackpts.load(NET, 1.0)
TP = np.array([x[:2] for x in tp]); TK = cKDTree(TP)
by = {}
for x in tp: by.setdefault(x[5], []).append((x[6], x[0], x[1]))
cat = pickle.load(open(os.path.join(NET, 'catenary.pkl'), 'rb'))
el_ribs = set(k.split('-')[1] for k in [s['key'] for s in cat['specs']] if k.startswith('cat-')) if cat['specs'] and isinstance(cat['specs'][0], dict) else set()
feats = []
for rid, l in by.items():
    l.sort(); pts = [(a, b) for _, a, b in l][::2] + [(l[-1][1], l[-1][2])]
    feats.append(line(pts, id=rid[:8], length=round(l[-1][0])))
save('tracks', feats)

# ---------- roads and road bridges
R = pickle.load(open(os.path.join(NET, 'Networks', 'roads.pkl'), 'rb'))
feats = [line(el_pts(el), id=key, kind=('bridge' if 'bridge' in key else 'road')) for key, el, bp in R['specs'] if el]
save('roads', feats)

# ---------- buildings (LoD2 ground polygons, UTM -> local)
B = json.load(open(sys.argv[3] if len(sys.argv) > 3 else 'lod2_fit.json'))
feats = []
for b in B:
    for kind, v in b['s']:
        if kind != 'G': continue
        r = np.array(v).reshape(-1, 3)[:, :2] - [geo.OFF_E, geo.OFF_N]
        feats.append(poly([r], id=b['id'], h=b.get('h'), f=b.get('f')))
        break
save('buildings', feats)

# ---------- platforms (our loft edges and back strips, as built)
import platforms
from geo import local
plats = []
for typ, oid, t, g in json.load(open('osm_plat_bridges.json')):
    if typ == 'way' and (t.get('railway') == 'platform' or t.get('public_transport') == 'platform') and oid != 31720800:
        plats.append((t.get('name') or '', t.get('ref') or '', [local(*q) for q in g]))
for pl in json.load(open('osm_ansbach_platforms.json')):
    plats.append((pl['name'], pl['ref'], [local(*p) for p in pl['ring']]))
pspecs, furn, pinfo = platforms.build(plats, tp, low_names={'Petersaurach': 0.30, 'Neuendettelsau': 0.55, 'Windsbach': 0.55})
save('platforms', [line(el_pts([(e[0], 0.0, e[2], e[3]) for e in s['el']], 2.0), id=s['key'],
                        kind=('strip' if s['key'].startswith(('fill-', 'back-')) else 'edge')) for s in pspecs])
save('furniture', [point(f[1], model=f[0][:-4]) for f in furn])

# ---------- ponds (water surfaces)
save('ponds', [poly([rr], id=str(oid), level=round(lvl, 2)) for oid, rr, lvl in water.ponds(TP)])

# ---------- catenary masts and cross spans
feats = []
for bp, p, h, rx, k in cat['masts']:
    kind = 'span' if 'LatSpan_Sc' in bp else ('hanger' if 'LatSpan_Ga' in bp else 'mast')
    if kind == 'span':
        Lm = int(bp.split('_')[-1][:-5]); r = np.array(rx); q = np.array(p)
        feats.append(line([q - r * Lm / 2, q + r * Lm / 2], model=bp[:-4], kind=kind))
    else:
        feats.append(point(p, model=bp[:-4], kind=kind))
save('catenary', feats)

# ---------- level crossings
lc = pickle.load(open(os.path.join(NET, 'lcross.pkl'), 'rb'))
save('crossings', [point(xz, osm=oid) for oid, xz, h, nh, nr in lc])

# ---------- platform markers and speed limits from Tracks.bin
root, _ = S.read(os.path.join(NET, 'Tracks.bin'))
def findall(n, name, acc):
    if getattr(n, 'name', None) == name: acc.append(n)
    for c in getattr(n, 'children', None) or []: findall(c, name, acc)
    return acc
def leaves(n, out):
    if hasattr(n, 'value') and not getattr(n, 'children', None): out.append(n)
    for c in getattr(n, 'children', None) or []: leaves(c, out)
    return out
ribpts = {rid: sorted(l) for rid, l in by.items()}
def rib_xy(rid, s):
    l = ribpts.get(rid)
    if not l: return None
    a = np.array([q[0] for q in l]); return (float(np.interp(s, a, [q[1] for q in l])), float(np.interp(s, a, [q[2] for q in l])))
feats = []
for rb in findall(root, 'Network::cTrackRibbon', []):
    dev = [x.value for x in leaves(rb.find('RibbonID')[0], []) if x.name == 'DevString']
    rid = dev[0] if dev else None
    for m in findall(rb, 'Network::cTrackMarkerProperty', []):
        d = {}
        for x in leaves(m, []): d.setdefault(x.name, []).append(x.value)
        if 'DisplayName' not in d: continue
        a, b = rib_xy(rid, d['_start'][0]), rib_xy(rid, d['_end'][0])
        if a and b:
            pts = [rib_xy(rid, s) for s in np.linspace(d['_start'][0], d['_end'][0], 12)]
            feats.append(line(pts, name=d['DisplayName'][0], kind='platform-marker'))
save('markers', feats)

# ---------- line axes with chainage (km), for "drive to km X" and surveys
import terrain as T
cr = json.load(open('osm_crossings.json'))['milestones']
tree53 = cKDTree(T.P_)
sk = sorted((float(T.S_[tree53.query(local(m['lat'], m['lon']))[1]]), float(m['km'])) for m in cr)
S_k = np.array([a for a, b in sk]); K_k = np.array([b for a, b in sk])
slope, icpt = np.linalg.lstsq(np.vstack([S_k, np.ones_like(S_k)]).T, K_k, rcond=None)[0]
feats = []
for s in np.arange(0, T.S_[-1], 25.0):
    xy = (float(np.interp(s, T.S_, T.P_[:, 0])), float(np.interp(s, T.S_, T.P_[:, 1])))
    feats.append(point(xy, line='5253', km=round(float(slope * s + icpt), 4), s=int(s)))
# 5902: OSM milestones on the line, densified every 25 m between them
o = json.load(open('osm_main.json'))
ref_of = {}
for wid, t, nids, g in o['ways']:
    for n_ in nids: ref_of.setdefault(n_, set()).add(t.get('ref'))
ms = {}
for nid_, t, la, lo in o['nodes']:
    if t.get('railway') == 'milestone' and '5902' in ref_of.get(nid_, ()):
        try: km = float(t.get('railway:position', '').replace(',', '.'))
        except ValueError: continue
        if km > 49.5: continue
        ms.setdefault(km, []).append(local(la, lo))
MK = sorted(ms); MP = np.array([np.mean(ms[k], axis=0) for k in MK])
for i in range(len(MK) - 1):
    a, b = MP[i], MP[i + 1]; L = float(np.hypot(*(b - a)))
    for f in np.arange(0, 1, 25.0 / max(L, 1)):
        # snap onto the nearest built track so the axis lies on the rails
        q = a + f * (b - a); j = TK.query(q)[1]
        feats.append(point(TP[j] if np.hypot(*(TP[j] - q)) < 15 else q, line='5902', km=round(MK[i] + f * (MK[i + 1] - MK[i]), 4)))
save('axis', feats)
json.dump({'name': 'Test Wicklesgreuth-Windsbach', 'lines': ['5253 Wicklesgreuth-Windsbach', '5902 Raitersaich-Ansbach'],
           'axes': ['5253', '5902'], 'layers': ['tracks', 'roads', 'buildings', 'platforms', 'furniture', 'ponds', 'catenary', 'crossings', 'markers', 'axis']},
          open(os.path.join(OUT, 'route.json'), 'w'), ensure_ascii=False, indent=1)
