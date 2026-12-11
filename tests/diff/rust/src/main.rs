//! Differential harness against Rust `prost`. Usage: diff_rs <workdir>
//! Reads cases.txt, raw.txt, utf8.txt; writes rs_cases.txt, rs_raw.txt, rs_utf8.txt.
use prost::Message;
use std::fmt::Write as _;
use std::fs;

#[derive(Clone, PartialEq, prost::Message)]
pub struct Nested {
    #[prost(int32, tag = "1")]
    pub x: i32,
    #[prost(string, tag = "2")]
    pub y: String,
}

#[derive(Clone, PartialEq, prost::Message)]
pub struct Everything {
    #[prost(int32, tag = "1")]
    pub a: i32,
    #[prost(int64, tag = "2")]
    pub b: i64,
    #[prost(uint32, tag = "3")]
    pub c: u32,
    #[prost(uint64, tag = "4")]
    pub d: u64,
    #[prost(sint32, tag = "5")]
    pub e: i32,
    #[prost(sint64, tag = "6")]
    pub f: i64,
    #[prost(bool, tag = "7")]
    pub g: bool,
    #[prost(fixed32, tag = "8")]
    pub h: u32,
    #[prost(fixed64, tag = "9")]
    pub i: u64,
    #[prost(sfixed32, tag = "10")]
    pub j: i32,
    #[prost(sfixed64, tag = "11")]
    pub k: i64,
    #[prost(float, tag = "12")]
    pub l: f32,
    #[prost(double, tag = "13")]
    pub m: f64,
    #[prost(string, tag = "14")]
    pub n: String,
    #[prost(bytes = "vec", tag = "15")]
    pub o: Vec<u8>,
    #[prost(message, optional, tag = "16")]
    pub p: Option<Nested>,
    #[prost(int32, repeated, tag = "17")]
    pub q: Vec<i32>,
    #[prost(string, repeated, tag = "18")]
    pub r: Vec<String>,
    #[prost(double, repeated, tag = "19")]
    pub s: Vec<f64>,
    #[prost(sint64, repeated, tag = "20")]
    pub t: Vec<i64>,
    #[prost(fixed32, repeated, tag = "21")]
    pub u: Vec<u32>,
    #[prost(uint64, repeated, tag = "22")]
    pub v: Vec<u64>,
    #[prost(float, repeated, tag = "23")]
    pub w: Vec<f32>,
}

#[derive(Clone, PartialEq, prost::Message)]
pub struct Empty {}

fn hex(b: &[u8]) -> String {
    let mut s = String::with_capacity(b.len() * 2);
    for x in b {
        let _ = write!(s, "{:02x}", x);
    }
    s
}

fn unhex(s: &str) -> Vec<u8> {
    let s = s.as_bytes();
    let mut out = Vec::with_capacity(s.len() / 2);
    let mut i = 0;
    while i + 1 < s.len() {
        let h = (s[i] as char).to_digit(16).unwrap() as u8;
        let l = (s[i + 1] as char).to_digit(16).unwrap() as u8;
        out.push(h * 16 + l);
        i += 2;
    }
    out
}

fn raw_input(line: &str) -> Vec<u8> {
    if line == "-" {
        Vec::new()
    } else {
        unhex(line)
    }
}

fn join<T, F: Fn(&T) -> String>(v: &[T], f: F) -> String {
    v.iter().map(f).collect::<Vec<_>>().join(",")
}

fn parse_list<T, F: Fn(&str) -> T>(v: &str, f: F) -> Vec<T> {
    if v.is_empty() {
        Vec::new()
    } else {
        v.split(',').map(f).collect()
    }
}

fn parse_spec(spec: &str) -> Everything {
    let mut m = Everything::default();
    for tok in spec.split(' ').filter(|t| !t.is_empty()) {
        let (k, v) = tok.split_once('=').unwrap();
        match k {
            "a" => m.a = v.parse().unwrap(),
            "b" => m.b = v.parse().unwrap(),
            "c" => m.c = v.parse().unwrap(),
            "d" => m.d = v.parse().unwrap(),
            "e" => m.e = v.parse().unwrap(),
            "f" => m.f = v.parse().unwrap(),
            "g" => m.g = v == "1",
            "h" => m.h = v.parse().unwrap(),
            "i" => m.i = v.parse().unwrap(),
            "j" => m.j = v.parse().unwrap(),
            "k" => m.k = v.parse().unwrap(),
            "l" => m.l = f32::from_bits(u32::from_str_radix(v, 16).unwrap()),
            "m" => m.m = f64::from_bits(u64::from_str_radix(v, 16).unwrap()),
            "n" => m.n = String::from_utf8(unhex(v)).unwrap(),
            "o" => m.o = unhex(v),
            "p" => {
                let mut nested = Nested::default();
                for part in v.split(',').filter(|t| !t.is_empty()) {
                    let (pk, pv) = part.split_once(':').unwrap();
                    match pk {
                        "x" => nested.x = pv.parse().unwrap(),
                        "y" => nested.y = String::from_utf8(unhex(pv)).unwrap(),
                        _ => panic!("bad nested key"),
                    }
                }
                m.p = Some(nested);
            }
            "q" => m.q = parse_list(v, |s| s.parse().unwrap()),
            "r" => m.r = v.split(',').map(|s| String::from_utf8(unhex(s)).unwrap()).collect(),
            "s" => m.s = parse_list(v, |s| f64::from_bits(u64::from_str_radix(s, 16).unwrap())),
            "t" => m.t = parse_list(v, |s| s.parse().unwrap()),
            "u" => m.u = parse_list(v, |s| s.parse().unwrap()),
            "v" => m.v = parse_list(v, |s| s.parse().unwrap()),
            "w" => m.w = parse_list(v, |s| f32::from_bits(u32::from_str_radix(s, 16).unwrap())),
            _ => panic!("bad spec key {}", k),
        }
    }
    m
}

fn spec_of(m: &Everything) -> String {
    let mut t: Vec<String> = Vec::new();
    if m.a != 0 {
        t.push(format!("a={}", m.a));
    }
    if m.b != 0 {
        t.push(format!("b={}", m.b));
    }
    if m.c != 0 {
        t.push(format!("c={}", m.c));
    }
    if m.d != 0 {
        t.push(format!("d={}", m.d));
    }
    if m.e != 0 {
        t.push(format!("e={}", m.e));
    }
    if m.f != 0 {
        t.push(format!("f={}", m.f));
    }
    if m.g {
        t.push("g=1".into());
    }
    if m.h != 0 {
        t.push(format!("h={}", m.h));
    }
    if m.i != 0 {
        t.push(format!("i={}", m.i));
    }
    if m.j != 0 {
        t.push(format!("j={}", m.j));
    }
    if m.k != 0 {
        t.push(format!("k={}", m.k));
    }
    if m.l.to_bits() != 0 {
        t.push(format!("l={:08x}", m.l.to_bits()));
    }
    if m.m.to_bits() != 0 {
        t.push(format!("m={:016x}", m.m.to_bits()));
    }
    if !m.n.is_empty() {
        t.push(format!("n={}", hex(m.n.as_bytes())));
    }
    if !m.o.is_empty() {
        t.push(format!("o={}", hex(&m.o)));
    }
    if let Some(p) = &m.p {
        let mut parts = Vec::new();
        if p.x != 0 {
            parts.push(format!("x:{}", p.x));
        }
        if !p.y.is_empty() {
            parts.push(format!("y:{}", hex(p.y.as_bytes())));
        }
        t.push(format!("p={}", parts.join(",")));
    }
    if !m.q.is_empty() {
        t.push(format!("q={}", join(&m.q, |x| x.to_string())));
    }
    if !m.r.is_empty() {
        t.push(format!("r={}", join(&m.r, |x| hex(x.as_bytes()))));
    }
    if !m.s.is_empty() {
        t.push(format!("s={}", join(&m.s, |x| format!("{:016x}", x.to_bits()))));
    }
    if !m.t.is_empty() {
        t.push(format!("t={}", join(&m.t, |x| x.to_string())));
    }
    if !m.u.is_empty() {
        t.push(format!("u={}", join(&m.u, |x| x.to_string())));
    }
    if !m.v.is_empty() {
        t.push(format!("v={}", join(&m.v, |x| x.to_string())));
    }
    if !m.w.is_empty() {
        t.push(format!("w={}", join(&m.w, |x| format!("{:08x}", x.to_bits()))));
    }
    t.join(" ")
}

fn lines_of(path: &str) -> Vec<String> {
    let text = fs::read_to_string(path).unwrap();
    let mut v: Vec<String> = text.split('\n').map(|s| s.to_string()).collect();
    if v.last().map(|s| s.is_empty()).unwrap_or(false) {
        v.pop();
    }
    v
}

fn main() {
    let work = std::env::args().nth(1).expect("usage: diff_rs <workdir>");
    let mut out = String::new();
    let (mut enc_mis, mut spec_mis, mut skipped) = (0, 0, 0);
    let cases = lines_of(&format!("{}/cases.txt", work));
    for (n, line) in cases.iter().enumerate() {
        let (spec, tigr) = line.split_once('\t').unwrap();
        let m = parse_spec(spec);
        // prost omits a singular float/double equal to 0.0, which includes -0.0 (Go and Tigr write it)
        let neg_zero = spec.split(' ').any(|t| t == "l=80000000" || t == "m=8000000000000000");
        if neg_zero {
            skipped += 1;
            out.push_str("-\n");
        } else {
            let h = hex(&m.encode_to_vec());
            if h != tigr {
                enc_mis += 1;
                if enc_mis <= 20 {
                    println!("MISMATCH enc line {}: spec={:.200}\n  prost={:.200}\n  tigr ={:.200}", n + 1, spec, h, tigr);
                }
            }
            out.push_str(&h);
            out.push('\n');
        }
        match Everything::decode(&unhex(tigr)[..]) {
            Ok(d) => {
                let s2 = spec_of(&d);
                if s2 != spec {
                    spec_mis += 1;
                    if spec_mis <= 20 {
                        println!("MISMATCH spec line {}: want={:.200}\n  got ={:.200}", n + 1, spec, s2);
                    }
                }
            }
            Err(e) => {
                spec_mis += 1;
                if spec_mis <= 20 {
                    println!("MISMATCH decode line {}: {}", n + 1, e);
                }
            }
        }
    }
    fs::write(format!("{}/rs_cases.txt", work), out).unwrap();
    println!("prost cases={} enc_mismatch={} spec_mismatch={} skipped_negzero={}", cases.len(), enc_mis, spec_mis, skipped);

    let mut raw_out = String::new();
    let raws = lines_of(&format!("{}/raw.txt", work));
    for line in &raws {
        raw_out.push_str(if Empty::decode(&raw_input(line)[..]).is_ok() { "OK\n" } else { "ERR\n" });
    }
    fs::write(format!("{}/rs_raw.txt", work), raw_out).unwrap();
    println!("prost raw={}", raws.len());

    let mut u_out = String::new();
    let us = lines_of(&format!("{}/utf8.txt", work));
    for line in &us {
        u_out.push_str(if Everything::decode(&unhex(line)[..]).is_ok() { "OK\n" } else { "ERR\n" });
    }
    fs::write(format!("{}/rs_utf8.txt", work), u_out).unwrap();
    println!("prost utf8={}", us.len());
}
