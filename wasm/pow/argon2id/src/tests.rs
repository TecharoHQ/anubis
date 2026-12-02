use super::*;

#[test]
fn rejects_legacy_proofs_and_accepts_new_work() {
    for length in [0, 64] {
        *DATA_LENGTH.lock().unwrap() = length;
        for nonce in [0u32, 1, 0x1234_5678, u32::MAX] {
            let mut legacy = [0; 32];
            Argon2::default()
                .hash_password_into(
                    &DATA_BUFFER[..length],
                    &(nonce as u64).to_be_bytes(),
                    &mut legacy,
                )
                .unwrap();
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
