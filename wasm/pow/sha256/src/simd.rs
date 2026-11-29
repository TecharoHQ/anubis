use core::arch::wasm32::{
    u32x4, u32x4_add, u32x4_extract_lane, u32x4_shl, u32x4_shr, u32x4_splat, v128, v128_bitselect,
    v128_or, v128_xor,
};

const INITIAL: [u32; 8] = [
    0x6a09_e667,
    0xbb67_ae85,
    0x3c6e_f372,
    0xa54f_f53a,
    0x510e_527f,
    0x9b05_688c,
    0x1f83_d9ab,
    0x5be0_cd19,
];

const K: [u32; 64] = [
    0x428a_2f98,
    0x7137_4491,
    0xb5c0_fbcf,
    0xe9b5_dba5,
    0x3956_c25b,
    0x59f1_11f1,
    0x923f_82a4,
    0xab1c_5ed5,
    0xd807_aa98,
    0x1283_5b01,
    0x2431_85be,
    0x550c_7dc3,
    0x72be_5d74,
    0x80de_b1fe,
    0x9bdc_06a7,
    0xc19b_f174,
    0xe49b_69c1,
    0xefbe_4786,
    0x0fc1_9dc6,
    0x240c_a1cc,
    0x2de9_2c6f,
    0x4a74_84aa,
    0x5cb0_a9dc,
    0x76f9_88da,
    0x983e_5152,
    0xa831_c66d,
    0xb003_27c8,
    0xbf59_7fc7,
    0xc6e0_0bf3,
    0xd5a7_9147,
    0x06ca_6351,
    0x1429_2967,
    0x27b7_0a85,
    0x2e1b_2138,
    0x4d2c_6dfc,
    0x5338_0d13,
    0x650a_7354,
    0x766a_0abb,
    0x81c2_c92e,
    0x9272_2c85,
    0xa2bf_e8a1,
    0xa81a_664b,
    0xc24b_8b70,
    0xc76c_51a3,
    0xd192_e819,
    0xd699_0624,
    0xf40e_3585,
    0x106a_a070,
    0x19a4_c116,
    0x1e37_6c08,
    0x2748_774c,
    0x34b0_bcb5,
    0x391c_0cb3,
    0x4ed8_aa4a,
    0x5b9c_ca4f,
    0x682e_6ff3,
    0x748f_82ee,
    0x78a5_636f,
    0x84c8_7814,
    0x8cc7_0208,
    0x90be_fffa,
    0xa450_6ceb,
    0xbef9_a3f7,
    0xc671_78f2,
];

#[inline(always)]
fn rotate(x: v128, n: u32) -> v128 {
    v128_or(u32x4_shr(x, n), u32x4_shl(x, 32 - n))
}

#[inline(always)]
#[allow(clippy::many_single_char_names)]
fn compress(state: &mut [v128; 8], mut w: [v128; 16]) {
    let [mut a, mut b, mut c, mut d, mut e, mut f, mut g, mut h] = *state;
    for (i, k) in K.into_iter().enumerate() {
        let j = i & 15;
        if i >= 16 {
            let x = w[(i - 15) & 15];
            let y = w[(i - 2) & 15];
            let s0 = v128_xor(v128_xor(rotate(x, 7), rotate(x, 18)), u32x4_shr(x, 3));
            let s1 = v128_xor(v128_xor(rotate(y, 17), rotate(y, 19)), u32x4_shr(y, 10));
            w[j] = u32x4_add(u32x4_add(w[j], s0), u32x4_add(w[(i - 7) & 15], s1));
        }
        let sum1 = v128_xor(v128_xor(rotate(e, 6), rotate(e, 11)), rotate(e, 25));
        let choose = v128_bitselect(f, g, e);
        let t1 = u32x4_add(
            u32x4_add(h, sum1),
            u32x4_add(choose, u32x4_add(u32x4_splat(k), w[j])),
        );
        let sum0 = v128_xor(v128_xor(rotate(a, 2), rotate(a, 13)), rotate(a, 22));
        let majority = v128_bitselect(b, c, v128_xor(a, c));
        let t2 = u32x4_add(sum0, majority);
        h = g;
        g = f;
        f = e;
        e = u32x4_add(d, t1);
        d = c;
        c = b;
        b = a;
        a = u32x4_add(t1, t2);
    }
    for (slot, value) in state.iter_mut().zip([a, b, c, d, e, f, g, h]) {
        *slot = u32x4_add(*slot, value);
    }
}

pub(super) struct Prepared {
    state: [v128; 8],
    tail: [v128; 32],
    blocks: usize,
    nonce_offset: usize,
    use_le: bool,
}

impl Prepared {
    pub(super) fn new(data: &[u8]) -> Self {
        let mut state = INITIAL.map(|word| u32x4_splat(word));
        let mut chunks = data.chunks_exact(64);
        for chunk in &mut chunks {
            let words = core::array::from_fn(|i| {
                u32x4_splat(u32::from_be_bytes([
                    chunk[i * 4],
                    chunk[i * 4 + 1],
                    chunk[i * 4 + 2],
                    chunk[i * 4 + 3],
                ]))
            });
            compress(&mut state, words);
        }
        let remainder = chunks.remainder();
        let nonce_offset = remainder.len();
        let blocks = (nonce_offset + 4 + 9).div_ceil(64);
        let mut tail = [0u8; 128];
        tail[..nonce_offset].copy_from_slice(remainder);
        tail[nonce_offset + 4] = 0x80;
        tail[blocks * 64 - 8..blocks * 64]
            .copy_from_slice(&((data.len() as u64 + 4) * 8).to_be_bytes());
        Self {
            state,
            tail: core::array::from_fn(|i| {
                u32x4_splat(u32::from_be_bytes([
                    tail[i * 4],
                    tail[i * 4 + 1],
                    tail[i * 4 + 2],
                    tail[i * 4 + 3],
                ]))
            }),
            blocks,
            nonce_offset,
            use_le: data.last().copied().unwrap_or(0) >= 128,
        }
    }

    pub(super) fn hash4(&self, mut nonces: [u32; 4]) -> [[u8; 32]; 4] {
        if self.use_le {
            nonces = nonces.map(u32::swap_bytes);
        }
        let nonce = u32x4(nonces[0], nonces[1], nonces[2], nonces[3]);
        let mut tail = self.tail;
        let word = self.nonce_offset / 4;
        let shift = [0, 8, 16, 24][self.nonce_offset % 4];
        tail[word] = v128_or(tail[word], u32x4_shr(nonce, shift));
        if shift != 0 {
            tail[word + 1] = v128_or(tail[word + 1], u32x4_shl(nonce, 32 - shift));
        }
        let mut state = self.state;
        for block in tail[..self.blocks * 16].chunks_exact(16) {
            compress(&mut state, core::array::from_fn(|i| block[i]));
        }
        let mut hashes = [[0u8; 32]; 4];
        for (i, value) in state.into_iter().enumerate() {
            let words = [
                u32x4_extract_lane::<0>(value),
                u32x4_extract_lane::<1>(value),
                u32x4_extract_lane::<2>(value),
                u32x4_extract_lane::<3>(value),
            ];
            for (hash, word) in hashes.iter_mut().zip(words) {
                hash[i * 4..i * 4 + 4].copy_from_slice(&word.to_be_bytes());
            }
        }
        hashes
    }
}
