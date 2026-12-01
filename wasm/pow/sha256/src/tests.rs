use super::*;

#[test]
fn scalar_nonce_encoding() {
    for last in [0, 127, 128, 255] {
        let data = [42, last];
        for nonce in [0u32, 1, 0x1234_5678, u32::MAX] {
            let mut message = data.to_vec();
            message.extend(if last >= 128 {
                nonce.to_le_bytes()
            } else {
                nonce.to_be_bytes()
            });
            assert_eq!(
                compute_hash_for(&data, nonce),
                <[u8; 32]>::from(Sha256::digest(&message))
            );
        }
    }
}

#[test]
fn difficulty_boundaries() {
    assert!(validate(&[255; 32], 0));
    assert!(validate(&[0; 32], 256));
    for leading in 0u16..256 {
        let mut hash = [0; 32];
        hash[usize::from(leading / 8)] = 0x80 >> (leading % 8);
        assert!(validate(&hash, u32::from(leading)));
        assert!(!validate(&hash, u32::from(leading) + 1));
    }
}

#[cfg(all(target_arch = "wasm32", target_feature = "simd128"))]
#[test]
fn four_lanes_match_sha2() {
    // Every alignment and padding boundary, plus the maximum host buffer size.
    let lengths = (0..=130).chain([255, 256, 257, 4095, 4096]);
    for len in lengths {
        for last in [0, 127, 128, 255] {
            let mut data: Vec<u8> = (0u8..=255)
                .cycle()
                .take(len)
                .map(|i| i.wrapping_mul(37))
                .collect();
            if let Some(byte) = data.last_mut() {
                *byte = last;
            }
            let prepared = simd::Prepared::new(&data);
            for nonces in [[0, 1, 2, 3], [0x1234_5678, 0x89ab_cdef, u32::MAX, 0]] {
                let hashes = prepared.hash4(nonces);
                for lane in 0..4 {
                    assert_eq!(
                        hashes[lane],
                        compute_hash_for(&data, nonces[lane]),
                        "length={len}, last={last}, lane={lane}"
                    );
                }
            }
        }
    }
}
