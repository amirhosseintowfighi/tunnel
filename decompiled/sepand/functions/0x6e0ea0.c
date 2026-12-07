// rea decompile_all
// name: main.(*NativeServer).loadCertificate
// address: 0x6e0ea0
// body: available
// range: 0x6e0ea0-0x6e112c inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___NativeServer__loadCertificate(main_NativeServer *n,bool count,error ~r0)

{
  string certFile;
  string keyFile;
  crypto_tls_Certificate ~r0_00;
  error ~r1;
  undefined8 *dst;
  int extraout_RAX;
  int iVar1;
  undefined8 *extraout_RAX_00;
  undefined7 in_register_00000019;
  void *~r0_01;
  void *extraout_RDI;
  void *extraout_RDI_00;
  void *~r0_02;
  int unaff_R14;
  uint8 *in_stack_fffffffffffffe60;
  int in_stack_fffffffffffffe68;
  uint8 *in_stack_fffffffffffffe70;
  int in_stack_fffffffffffffe78;
  undefined8 in_stack_fffffffffffffe80;
  undefined8 in_stack_fffffffffffffe88;
  undefined8 in_stack_fffffffffffffe90;
  undefined8 in_stack_fffffffffffffe98;
  undefined8 in_stack_fffffffffffffea0;
  undefined8 in_stack_fffffffffffffea8;
  undefined8 in_stack_fffffffffffffeb0;
  undefined8 in_stack_fffffffffffffeb8;
  undefined8 in_stack_fffffffffffffec0;
  undefined8 in_stack_fffffffffffffec8;
  undefined8 in_stack_fffffffffffffed0;
  undefined1 in_stack_fffffffffffffed8 [32];
  internal_abi_ITab *in_stack_fffffffffffffef8;
  void *in_stack_ffffffffffffff00;
  undefined1 auStack_f6 [238];
  
                    /* Unresolved local var: crypto/tls.Certificate * &pair@[???]
                       Unresolved local var: error err@[???] */
  ~r0_01 = (void *)CONCAT71(in_register_00000019,count);
  while (auStack_f6 + -0x2a <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
    ~r0_01 = (void *)((uint)~r0_01 & 0xff);
  }
  runtime_newobject((internal_abi_Type *)&DAT_00abd2f8,~r0_01);
  certFile.len = in_stack_fffffffffffffe68;
  certFile.str = in_stack_fffffffffffffe60;
  keyFile.len = in_stack_fffffffffffffe78;
  keyFile.str = in_stack_fffffffffffffe70;
  ~r0_00.Certificate.len = in_stack_fffffffffffffe88;
  ~r0_00.Certificate.array = (__uint8 *)in_stack_fffffffffffffe80;
  ~r0_00.Certificate.cap = in_stack_fffffffffffffe90;
  ~r0_00.PrivateKey._type = (internal_abi_Type *)in_stack_fffffffffffffe98;
  ~r0_00.PrivateKey.data = (void *)in_stack_fffffffffffffea0;
  ~r0_00.SupportedSignatureAlgorithms.array =
       (crypto_tls_SignatureScheme *)in_stack_fffffffffffffea8;
  ~r0_00.SupportedSignatureAlgorithms.len = in_stack_fffffffffffffeb0;
  ~r0_00.SupportedSignatureAlgorithms.cap = in_stack_fffffffffffffeb8;
  ~r0_00.OCSPStaple.array = (uint8 *)in_stack_fffffffffffffec0;
  ~r0_00.OCSPStaple.len = in_stack_fffffffffffffec8;
  ~r0_00.OCSPStaple.cap = in_stack_fffffffffffffed0;
  ~r0_00.SignedCertificateTimestamps.array = (__uint8 *)in_stack_fffffffffffffed8._0_8_;
  ~r0_00.SignedCertificateTimestamps.len = in_stack_fffffffffffffed8._8_8_;
  ~r0_00.SignedCertificateTimestamps.cap = in_stack_fffffffffffffed8._16_8_;
  ~r0_00.Leaf = (crypto_x509_Certificate *)in_stack_fffffffffffffed8._24_8_;
  ~r1.data = in_stack_ffffffffffffff00;
  ~r1.tab = in_stack_fffffffffffffef8;
  crypto_tls_LoadX509KeyPair(certFile,keyFile,~r0_00,~r1);
  iVar1 = extraout_RAX;
  ~r0_02 = extraout_RDI;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_wbMove((internal_abi_Type *)&DAT_00abd2f8,dst,auStack_f6 + -10);
    ~r0_02 = extraout_RDI_00;
  }
  *dst = in_stack_fffffffffffffe60;
  dst[1] = in_stack_fffffffffffffe68;
  dst[2] = in_stack_fffffffffffffe70;
  dst[3] = in_stack_fffffffffffffe78;
  dst[4] = in_stack_fffffffffffffe80;
  dst[5] = in_stack_fffffffffffffe88;
  dst[6] = in_stack_fffffffffffffe90;
  dst[7] = in_stack_fffffffffffffe98;
  dst[8] = in_stack_fffffffffffffea0;
  dst[9] = in_stack_fffffffffffffea8;
  dst[10] = in_stack_fffffffffffffeb0;
  dst[0xb] = in_stack_fffffffffffffeb8;
  dst[0xc] = in_stack_fffffffffffffec0;
  dst[0xd] = in_stack_fffffffffffffec8;
  dst[0xd] = in_stack_fffffffffffffec8;
  dst[0xe] = in_stack_fffffffffffffed0;
  if (iVar1 != 0) {
    LOCK();
    (n->reloadError).v = 1;
    UNLOCK();
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_02);
    extraout_RAX_00[1] = 0x19;
    *extraout_RAX_00 = &DAT_0076349d;
    return;
  }
  sync_atomic_StorePointer(&(n->cert).v,dst);
  LOCK();
  (n->reloadError).v = 0;
  UNLOCK();
  if ((char)~r0_01 != '\0') {
    LOCK();
    (n->reloads).v = (n->reloads).v + 1;
    UNLOCK();
  }
  return;
}

