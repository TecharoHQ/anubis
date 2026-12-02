use anubis::{DATA_BUFFER, DATA_LENGTH, encode_nonce, update_nonce};
use anubis_pow::Comparison;
use sha2::{Digest, Sha256};
use std::sync::{LazyLock, Mutex};

#[cfg(all(target_arch = "wasm32", target_feature = "simd128"))]
mod simd;

/// SHA-256 hashes are 32 bytes (256 bits). These are stored in static buffers due to the
/// fact that you cannot easily pass data from host space to WebAssembly space.
pub static RESULT_HASH: LazyLock<Mutex<[u8; 32]>> = LazyLock::new(|| Mutex::new([0; 32]));

pub static VERIFICATION_HASH: LazyLock<Mutex<[u8; 32]>> = LazyLock::new(|| Mutex::new([0; 32]));

/// Computes hash for given nonce.
///
/// This differs from the JavaScript implementations by constructing the hash differently. In
/// JavaScript implementations, the SHA-256 input is the result of appending the nonce as an
/// integer to the hex-formatted challenge, eg:
///
///     sha256(`${challenge}${nonce}`);
///
/// This **does work**, however I think that this can be done a bit better by operating on the
/// challenge bytes _directly_ and treating the nonce as a salt.
///
/// The nonce is also randomly encoded in either big or little endian depending on the last
/// byte of the data buffer in an effort to make it more annoying to automate with GPUs.
fn compute_hash(nonce: u32) -> [u8; 32] {
    let data = &DATA_BUFFER;
    let data_len = *DATA_LENGTH.lock().unwrap();
    let data_slice: &[u8] = &data[..data_len];
    compute_hash_for(data_slice, nonce)
}

fn compute_hash_for(data_slice: &[u8], nonce: u32) -> [u8; 32] {
    let nonce = encode_nonce(nonce);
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

/// This function is the main entrypoint for the Anubis proof of work implementation.
///
/// This expects `DATA_BUFFER` to be prepopulated with the challenge value as "raw bytes".
/// The definition of what goes in the data buffer is an exercise for the implementor, but
/// for SHA-256 we store the hash as "raw bytes". The data buffer is intentionally oversized
/// so that the challenge value can be expanded in the future.
///
/// `difficulty` is the number of leading transformed hash bits that must match the
/// challenge-derived target. This will be validated by the server.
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
    #[cfg(all(target_arch = "wasm32", target_feature = "simd128"))]
    {
        simd_work(difficulty, initial_nonce, iterand)
    }
    #[cfg(not(all(target_arch = "wasm32", target_feature = "simd128")))]
    {
        sha2_work(difficulty, initial_nonce, iterand)
    }
}

#[cfg(all(target_arch = "wasm32", target_feature = "simd128"))]
fn simd_work(difficulty: u32, initial_nonce: u32, iterand: u32) -> u32 {
    let comparison = Comparison::new(&DATA_BUFFER[..*DATA_LENGTH.lock().unwrap()]);
    let mut nonce = initial_nonce;
    let prepared = simd::Prepared::new(&DATA_BUFFER[..*DATA_LENGTH.lock().unwrap()]);

    loop {
        let hashes = prepared.hash4([
            nonce,
            nonce.wrapping_add(iterand),
            nonce.wrapping_add(iterand.wrapping_mul(2)),
            nonce.wrapping_add(iterand.wrapping_mul(3)),
        ]);

        for hash in hashes {
            if comparison.matches(&hash, nonce, difficulty) {
                RESULT_HASH.lock().unwrap().copy_from_slice(&hash);
                return nonce;
            }

            let old_nonce = nonce;
            nonce = nonce.wrapping_add(iterand);
            if (nonce >> 10) != (old_nonce >> 10) {
                update_nonce(nonce);
            }
        }
    }
}

#[cfg(not(all(target_arch = "wasm32", target_feature = "simd128")))]
fn sha2_work(difficulty: u32, initial_nonce: u32, iterand: u32) -> u32 {
    let comparison = Comparison::new(&DATA_BUFFER[..*DATA_LENGTH.lock().unwrap()]);
    let mut nonce = initial_nonce;

    loop {
        let hash = compute_hash(nonce);

        if comparison.matches(&hash, nonce, difficulty) {
            // If the challenge worked, copy the bytes into `RESULT_HASH` so the runtime
            // can pick it up.
            let mut result = RESULT_HASH.lock().unwrap();
            result.copy_from_slice(&hash);
            return nonce;
        }

        let old_nonce = nonce;
        nonce = nonce.wrapping_add(iterand);

        // Report progress each time the search crosses into a new 1024-value window of the
        // nonce space, i.e. roughly every 1024 nonce values. The reported nonce approximates
        // the total work done across all worker threads, which the client turns into a
        // progress bar and hashrate. Comparing the shifted window (rather than the original
        // `nonce > old_nonce + 1023`) reports correctly for any `iterand` and stays correct
        // across the u32 wraparound. (Only the nonce-0 worker's callback is live; the caller
        // silences the rest.)
        if (nonce >> 10) != (old_nonce >> 10) {
            update_nonce(nonce);
        }
    }
}

/// This function is called by the server in order to validate a proof-of-work challenge.
/// This expects `DATA_BUFFER` to be set to the challenge value and `VERIFICATION_HASH` to
/// be set to the "raw bytes" of the SHA-256 hash that the client calculated.
///
/// If everything is good, it returns true. Otherwise, it returns false.
///
/// XXX(Xe): this could probably return an error code for what step fails, but this is fine
/// for now.
#[unsafe(no_mangle)]
pub extern "C" fn anubis_validate(nonce: u32, difficulty: u32) -> bool {
    let computed = compute_hash(nonce);
    let comparison = Comparison::new(&DATA_BUFFER[..*DATA_LENGTH.lock().unwrap()]);
    let valid = comparison.matches(&computed, nonce, difficulty);
    if !valid {
        return false;
    }

    let verification = VERIFICATION_HASH.lock().unwrap();
    computed == *verification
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

#[cfg(test)]
mod tests;
