use anubis::{DATA_BUFFER, DATA_LENGTH, update_nonce};
use sha2::{Digest, Sha256};
use std::sync::{LazyLock, Mutex};

/// SHA-256 hashes are 32 bytes (256 bits). These are stored in static buffers due to the
/// fact that you cannot easily pass data from host space to WebAssembly space.
pub static RESULT_HASH: LazyLock<Mutex<[u8; 32]>> = LazyLock::new(|| Mutex::new([0; 32]));

pub static VERIFICATION_HASH: LazyLock<Mutex<[u8; 32]>> = LazyLock::new(|| Mutex::new([0; 32]));

/// Core validation function. Compare each bit in the hash by progressively masking bits until
/// some are found to not be matching.
fn validate(hash: &[u8], difficulty: u32) -> bool {
    let mut remaining = difficulty;
    for &byte in hash {
        if remaining == 0 {
            break;
        }

        if remaining >= 8 {
            if byte != 0 {
                return false;
            }
            remaining -= 8;
        } else {
            let mask = 0xFF << (8 - remaining);
            if (byte & mask) != 0 {
                return false;
            }
            remaining = 0;
        }
    }
    true
}

/// Computes hash for given nonce.
///
/// The SHA-256 input is the challenge bytes followed by the four nonce bytes, rather than a
/// hex-formatted `challenge || nonce` string. The nonce is encoded little-endian when the
/// challenge's last byte is >= 0x80 and big-endian otherwise, which is what the server's
/// `anubis_validate` expects.
fn compute_hash(nonce: u32) -> [u8; 32] {
    let data = &DATA_BUFFER;
    let data_len = *DATA_LENGTH.lock().unwrap();
    let data_slice: &[u8] = &data[..data_len];
    let use_le = data_slice.last().copied().unwrap_or(0) >= 128;

    let mut hasher = Sha256::new();
    hasher.update(data_slice);
    hasher.update(if use_le {
        nonce.to_le_bytes()
    } else {
        nonce.to_be_bytes()
    });
    hasher.finalize().into()
}

/// Search with the `sha2` crate, one nonce at a time. This is the fallback for builds without
/// wasm SIMD (the baseline and mvp tiers).
#[cfg(not(target_feature = "simd128"))]
fn work(difficulty: u32, initial_nonce: u32, iterand: u32) -> u32 {
    let mut nonce = initial_nonce;

    loop {
        let hash = compute_hash(nonce);

        if validate(&hash, difficulty) {
            let mut result = RESULT_HASH.lock().unwrap();
            result.copy_from_slice(&hash);
            return nonce;
        }

        let old_nonce = nonce;
        nonce = nonce.wrapping_add(iterand);

        if (nonce >> 10) != (old_nonce >> 10) {
            update_nonce(nonce);
        }
    }
}

/// Four nonces at a time with wasm SIMD. The challenge is 64 bytes in practice, so candidates
/// need two compressions; with four lanes that is still half a compression per hash.
#[cfg(target_feature = "simd128")]
fn work(difficulty: u32, initial_nonce: u32, iterand: u32) -> u32 {
    unsafe { simd::work(difficulty, initial_nonce, iterand) }
}

/// This function is the main entrypoint for the Anubis proof of work implementation.
///
/// This expects `DATA_BUFFER` to be prepopulated with the challenge value as "raw bytes".
///
/// `difficulty` is the number of leading bits that must match `0` in order for the
/// challenge to be successfully passed. This will be validated by the server.
///
/// `initial_nonce` is the initial value of the nonce (number used once). This nonce will be
/// appended to the challenge value in order to find a hash matching the specified
/// difficulty.
///
/// `iterand` (noun form of iterate) is the amount that the nonce should be increased by
/// every iteration of the proof of work loop. This will vary by how many threads are
/// running the proof-of-work check, and also functions as a thread ID. This prevents
/// wasting CPU time retrying a hash+nonce pair that likely won't work.
#[unsafe(no_mangle)]
pub extern "C" fn anubis_work(difficulty: u32, initial_nonce: u32, iterand: u32) -> u32 {
    let iterand = if iterand == 0 { 1 } else { iterand };
    work(difficulty, initial_nonce, iterand)
}

/// This function is called by the server in order to validate a proof-of-work challenge.
/// This expects `DATA_BUFFER` to be set to the challenge value and `VERIFICATION_HASH` to
/// be set to the "raw bytes" of the SHA-256 hash that the client calculated.
///
/// If everything is good, it returns true. Otherwise, it returns false.
#[unsafe(no_mangle)]
pub extern "C" fn anubis_validate(nonce: u32, difficulty: u32) -> bool {
    let computed = compute_hash(nonce);
    let valid = validate(&computed, difficulty);
    if !valid {
        return false;
    }

    let verification = VERIFICATION_HASH.lock().unwrap();
    computed == *verification
}

#[cfg(target_feature = "simd128")]
mod simd {
    #![allow(unsafe_op_in_unsafe_fn)]

    use super::{DATA_BUFFER, DATA_LENGTH, RESULT_HASH, update_nonce, validate};
    use core::arch::wasm32::*;

    const IV: [u32; 8] = [
        0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a, 0x510e527f, 0x9b05688c, 0x1f83d9ab,
        0x5be0cd19,
    ];

    const K: [u32; 64] = [
        0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4,
        0xab1c5ed5, 0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe,
        0x9bdc06a7, 0xc19bf174, 0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f,
        0x4a7484aa, 0x5cb0a9dc, 0x76f988da, 0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7,
        0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967, 0x27b70a85, 0x2e1b2138, 0x4d2c6dfc,
        0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85, 0xa2bfe8a1, 0xa81a664b,
        0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070, 0x19a4c116,
        0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
        0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7,
        0xc67178f2,
    ];

    #[inline(always)]
    unsafe fn rotr(x: v128, n: u32) -> v128 {
        v128_or(u32x4_shr(x, n), i32x4_shl(x, 32 - n))
    }

    #[inline(always)]
    unsafe fn compress(h: &mut [v128; 8], w: &mut [v128; 16]) {
        let mut a = h[0];
        let mut b = h[1];
        let mut c = h[2];
        let mut d = h[3];
        let mut e = h[4];
        let mut f = h[5];
        let mut g = h[6];
        let mut hh = h[7];

        for i in 0..64 {
            if i >= 16 {
                let w15 = w[(i - 15) & 15];
                let s0 = v128_xor(v128_xor(rotr(w15, 7), rotr(w15, 18)), u32x4_shr(w15, 3));
                let w2 = w[(i - 2) & 15];
                let s1 = v128_xor(v128_xor(rotr(w2, 17), rotr(w2, 19)), u32x4_shr(w2, 10));
                w[i & 15] = i32x4_add(
                    i32x4_add(w[i & 15], s0),
                    i32x4_add(w[(i - 7) & 15], s1),
                );
            }

            let s1 = v128_xor(v128_xor(rotr(e, 6), rotr(e, 11)), rotr(e, 25));
            let ch = v128_xor(v128_and(e, f), v128_andnot(g, e));
            let t1 = i32x4_add(
                i32x4_add(hh, s1),
                i32x4_add(ch, i32x4_add(u32x4_splat(K[i]), w[i & 15])),
            );
            let s0 = v128_xor(v128_xor(rotr(a, 2), rotr(a, 13)), rotr(a, 22));
            let maj = v128_xor(v128_xor(v128_and(a, b), v128_and(a, c)), v128_and(b, c));
            let t2 = i32x4_add(s0, maj);

            hh = g;
            g = f;
            f = e;
            e = i32x4_add(d, t1);
            d = c;
            c = b;
            b = a;
            a = i32x4_add(t1, t2);
        }

        h[0] = i32x4_add(h[0], a);
        h[1] = i32x4_add(h[1], b);
        h[2] = i32x4_add(h[2], c);
        h[3] = i32x4_add(h[3], d);
        h[4] = i32x4_add(h[4], e);
        h[5] = i32x4_add(h[5], f);
        h[6] = i32x4_add(h[6], g);
        h[7] = i32x4_add(h[7], hh);
    }

    #[inline(always)]
    unsafe fn lane_u32(x: v128, lane: usize) -> u32 {
        match lane {
            0 => i32x4_extract_lane::<0>(x) as u32,
            1 => i32x4_extract_lane::<1>(x) as u32,
            2 => i32x4_extract_lane::<2>(x) as u32,
            _ => i32x4_extract_lane::<3>(x) as u32,
        }
    }

    #[inline(always)]
    unsafe fn digest_lane(h: &[v128; 8], lane: usize) -> [u8; 32] {
        let mut out = [0u8; 32];
        for i in 0..8 {
            out[4 * i..4 * i + 4].copy_from_slice(&lane_u32(h[i], lane).to_be_bytes());
        }
        out
    }

    pub unsafe fn work(difficulty: u32, initial_nonce: u32, iterand: u32) -> u32 {
        let data_len = *DATA_LENGTH.lock().unwrap();
        let data = &DATA_BUFFER[..data_len];
        let use_le = data.last().copied().unwrap_or(0) >= 128;

        // Padded message with the four nonce bytes left as zero. Only the words the nonce
        // touches are patched per candidate; everything else is shared by the whole search.
        let total = data_len + 4;
        let blocks = (total + 9 + 63) / 64;
        let mut msg = vec![0u8; blocks * 64];
        msg[..data_len].copy_from_slice(data);
        msg[data_len + 4] = 0x80;
        let bits = (total as u64) * 8;
        msg[blocks * 64 - 8..].copy_from_slice(&bits.to_be_bytes());

        let mut words = vec![0u32; blocks * 16];
        for (i, word) in words.iter_mut().enumerate() {
            *word = u32::from_be_bytes([
                msg[4 * i],
                msg[4 * i + 1],
                msg[4 * i + 2],
                msg[4 * i + 3],
            ]);
        }

        let r = data_len & 3;
        let wp_a = data_len >> 2;
        let mut wp_b = usize::MAX;
        let mut keep_a = 0u32;
        let mut shift_a = 0u32;
        let mut keep_b = 0u32;
        let mut shift_b = 0u32;
        if r > 0 {
            let b = 4 - r;
            keep_a = 0xffff_ffffu32 << (8 * b);
            shift_a = (8 * r) as u32;
            wp_b = wp_a + 1;
            // The nonce owns the high r bytes of word B, so keep the low 4 - r bytes.
            keep_b = 0xffff_ffffu32 >> (8 * r);
            shift_b = (8 * b) as u32;
        }

        let mut nonce = initial_nonce;
        loop {
            let window = nonce >> 10;
            let mut cand = [0u32; 4];
            let mut nonce_words = [0u32; 4];
            for j in 0..4 {
                cand[j] = nonce;
                nonce = nonce.wrapping_add(iterand);
                nonce_words[j] = if use_le {
                    cand[j].swap_bytes()
                } else {
                    cand[j]
                };
            }

            let mut vv = i32x4_splat(0);
            vv = i32x4_replace_lane::<0>(vv, nonce_words[0] as i32);
            vv = i32x4_replace_lane::<1>(vv, nonce_words[1] as i32);
            vv = i32x4_replace_lane::<2>(vv, nonce_words[2] as i32);
            vv = i32x4_replace_lane::<3>(vv, nonce_words[3] as i32);
            let ka = u32x4_splat(keep_a);
            let kb = u32x4_splat(keep_b);

            let mut h = [
                u32x4_splat(IV[0]),
                u32x4_splat(IV[1]),
                u32x4_splat(IV[2]),
                u32x4_splat(IV[3]),
                u32x4_splat(IV[4]),
                u32x4_splat(IV[5]),
                u32x4_splat(IV[6]),
                u32x4_splat(IV[7]),
            ];

            for block in 0..blocks {
                let mut w = [u32x4_splat(0); 16];
                for i in 0..16 {
                    let idx = block * 16 + i;
                    let sv = u32x4_splat(words[idx]);
                    w[i] = if idx == wp_a {
                        v128_or(v128_and(sv, ka), u32x4_shr(vv, shift_a))
                    } else if idx == wp_b {
                        v128_or(u32x4_shl(vv, shift_b), v128_and(sv, kb))
                    } else {
                        sv
                    };
                }
                compress(&mut h, &mut w);
            }

            let found: Option<(usize, [u8; 32])> = if difficulty == 0 {
                Some((0, digest_lane(&h, 0)))
            } else if difficulty <= 32 {
                let limit = 1u32 << (32 - difficulty);
                let mask = i32x4_bitmask(u32x4_lt(h[0], u32x4_splat(limit)));
                if mask == 0 {
                    None
                } else {
                    let lane = mask.trailing_zeros() as usize;
                    Some((lane, digest_lane(&h, lane)))
                }
            } else {
                let mut hit = None;
                for lane in 0..4 {
                    let digest = digest_lane(&h, lane);
                    if validate(&digest, difficulty) {
                        hit = Some((lane, digest));
                        break;
                    }
                }
                hit
            };

            if let Some((lane, digest)) = found {
                let mut result = RESULT_HASH.lock().unwrap();
                result.copy_from_slice(&digest);
                return cand[lane];
            }

            if (nonce >> 10) != window {
                update_nonce(nonce);
            }
        }
    }
}

// These functions exist to give pointers and lengths to the runtime around the Anubis
// checks, this allows JavaScript and Go to safely manipulate the memory layout that Rust
// has statically allocated at compile time without having to assume how the Rust compiler
// is going to lay it out.

#[unsafe(no_mangle)]
pub extern "C" fn result_hash_ptr() -> *const u8 {
    let challenge = RESULT_HASH.lock().unwrap();
    challenge.as_ptr()
}

#[unsafe(no_mangle)]
pub extern "C" fn result_hash_size() -> usize {
    RESULT_HASH.lock().unwrap().len()
}

#[unsafe(no_mangle)]
pub extern "C" fn verification_hash_ptr() -> *const u8 {
    let verification = VERIFICATION_HASH.lock().unwrap();
    verification.as_ptr()
}

#[unsafe(no_mangle)]
pub extern "C" fn verification_hash_size() -> usize {
    VERIFICATION_HASH.lock().unwrap().len()
}
