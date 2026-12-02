use super::*;

#[test]
fn scalar_nonce_encoding() {
    for last in [0, 127, 128, 255] {
        let data = [42, last];
        for nonce in [0u32, 1, 0x1234_5678, u32::MAX] {
            let mut message = data.to_vec();
            message.extend(if last >= 128 {
                (nonce ^ 1).to_le_bytes()
            } else {
                (nonce ^ 1).to_be_bytes()
            });
            assert_eq!(
                compute_hash_for(&data, nonce),
                <[u8; 32]>::from(Sha256::digest(&message))
            );
        }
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

#[test]
fn rejects_legacy_proofs_and_accepts_new_work() {
    for length in [0, 64] {
        *DATA_LENGTH.lock().unwrap() = length;
        for nonce in [0u32, 1, 0x1234_5678, u32::MAX] {
            let mut hasher = Sha256::new();
            hasher.update(&DATA_BUFFER[..length]);
            hasher.update(nonce.to_be_bytes());
            let legacy: [u8; 32] = hasher.finalize().into();
            *VERIFICATION_HASH.lock().unwrap() = legacy;
            assert!(
                !anubis_validate(nonce, 0),
                "legacy nonce={nonce}, length={length}"
            );

            assert_eq!(anubis_work(0, nonce, 1), nonce);
            *VERIFICATION_HASH.lock().unwrap() = *RESULT_HASH.lock().unwrap();
            assert!(anubis_validate(nonce, 0));
        }
        let comparison = anubis_pow::Comparison::new(&DATA_BUFFER[..length]);
        let (nonce, old_proof) = (0..1024)
            .map(|nonce| (nonce, compute_hash(nonce)))
            .find(|(nonce, hash)| hash[0] & 0xf0 == 0 && !comparison.matches(hash, *nonce, 4))
            .expect("a proof accepted only by the old leading-zero rule");
        *VERIFICATION_HASH.lock().unwrap() = old_proof;
        assert!(!anubis_validate(nonce, 4));

        let nonce = anubis_work(1, u32::MAX, 3);
        *VERIFICATION_HASH.lock().unwrap() = *RESULT_HASH.lock().unwrap();
        assert!(anubis_validate(nonce, 1));
        assert!(comparison.matches(&RESULT_HASH.lock().unwrap(), nonce, 1));
        assert!(!anubis_validate(nonce.wrapping_add(1), 0));
    }
}
