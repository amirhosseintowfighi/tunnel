// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.Config.DTLSConfig
// address: 0x714f00
// body: available
// range: 0x714f00-0x71562b inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x007154c2) */
/* WARNING: Removing unreachable block (ram,0x00715319) */
/* WARNING: Removing unreachable block (ram,0x0071537a) */
/* WARNING: Removing unreachable block (ram,0x00715547) */
/* Golang function info: {@address 00a63ae8 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/config.go:173
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.Config.DTLSConfig() ???
   Golang signature [params_missing, return_info_missing]: func (Config) DTLSConfig(???) ???
   Golang method in type {@address 00812660 tunnel.Config} */

undefined1  [24]
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_Config_DTLSConfig
          (pxcloud_next_internal_tunnel_Config self)

{
  int *piVar1;
  undefined1 auVar2 [24];
  __byte data;
  undefined1 auVar3 [24];
  int extraout_RAX;
  errors_errorString *peVar4;
  encoding_pem_Block *peVar5;
  int iVar6;
  crypto_tls_Certificate *pcVar7;
  github_com_pion_dtls_v3_internal_ciphersuite_ID (*pagVar8) [1];
  struct___F_uintptr__X0___uint8__ *psVar9;
  byte bVar15;
  undefined1 auVar10 [24];
  undefined1 auVar11 [24];
  undefined1 auVar12 [24];
  undefined1 auVar13 [24];
  undefined1 auVar14 [24];
  undefined8 uVar16;
  undefined8 uVar17;
  string format;
  error eVar18;
  __byte _Var19;
  __byte certPEMBlock;
  multireturn_crypto_x509_Certificate___error_ mVar20;
  multireturn_encoding_pem_Block_____byte_ mVar21;
  multireturn___byte_error_ mVar22;
  __any a;
  undefined1 local_288 [16];
  int local_278;
  crypto_PrivateKey_itab *pcStack_270;
  unsafe_Pointer local_268;
  crypto_tls_SignatureScheme *pcStack_260;
  int local_258;
  int iStack_250;
  uint8 *local_248;
  int iStack_240;
  int local_238;
  __uint8 *p_Stack_230;
  int local_228;
  int iStack_220;
  crypto_x509_Certificate *pcStack_218;
  undefined1 local_208 [40];
  undefined8 local_1e0;
  undefined8 uStack_1d8;
  undefined8 local_1d0;
  undefined8 uStack_1c8;
  uint8 local_1c0 [32];
  uint8 local_1a0 [32];
  uint8 local_180 [32];
  int local_160;
  int local_158;
  int local_150;
  crypto_x509_CertPool *local_148;
  uint8 *local_140;
  crypto_x509_Certificate *local_138;
  __uint8 *local_130;
  int iStack_128;
  int local_120;
  crypto_PrivateKey_itab *pcStack_118;
  unsafe_Pointer local_110;
  crypto_tls_SignatureScheme *pcStack_108;
  int local_100;
  int iStack_f8;
  uint8 *local_f0;
  int iStack_e8;
  int local_e0;
  __uint8 *p_Stack_d8;
  int local_d0;
  int iStack_c8;
  crypto_x509_Certificate *pcStack_c0;
  undefined8 local_b8 [2];
  undefined8 local_a8;
  undefined8 uStack_a0;
  undefined8 local_98;
  undefined8 uStack_90;
  undefined8 local_88;
  undefined8 uStack_80;
  undefined8 local_78;
  undefined8 uStack_70;
  undefined8 local_68;
  undefined8 uStack_60;
  undefined8 local_58;
  undefined8 uStack_50;
  undefined8 local_48;
  undefined8 uStack_40;
  undefined8 uStack_38;
  dtls_Config *local_28;
  internal_runtime_maps_Map *local_20;
  internal_runtime_maps_Map *local_18;
  uint8 *local_10;
  
  uVar16 = 0;
  uVar17 = 0;
  while (local_208 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  _Var19 = runtime::runtime_stringtoslicebyte(&local_180,self.Certificate);
  local_158 = _Var19.cap;
  local_150 = _Var19.len;
  local_10 = _Var19.array;
  _Var19 = runtime::runtime_stringtoslicebyte(&local_1a0,self.PrivateKey);
  certPEMBlock.len = local_150;
  certPEMBlock.array = local_10;
  certPEMBlock.cap = local_158;
  local_a8 = uVar16;
  uStack_a0 = uVar17;
  local_98 = uVar16;
  uStack_90 = uVar17;
  local_88 = uVar16;
  uStack_80 = uVar17;
  local_78 = uVar16;
  uStack_70 = uVar17;
  local_68 = uVar16;
  uStack_60 = uVar17;
  local_58 = uVar16;
  uStack_50 = uVar17;
  local_48 = uVar16;
  uStack_40 = uVar16;
  uStack_38 = uVar17;
  crypto/tls::crypto_tls_X509KeyPair(certPEMBlock,_Var19);
  local_130 = (__uint8 *)local_288._0_8_;
  iStack_128 = local_288._8_8_;
  local_120 = local_278;
  pcStack_118 = pcStack_270;
  local_110 = local_268;
  pcStack_108 = pcStack_260;
  local_100 = local_258;
  iStack_f8 = iStack_250;
  local_f0 = local_248;
  iStack_e8 = iStack_240;
  local_e0 = local_238;
  p_Stack_d8 = p_Stack_230;
  local_d0 = local_228;
  iStack_c8 = iStack_220;
  pcStack_c0 = pcStack_218;
  if (extraout_RAX != 0) {
    local_b8[0] = *(undefined8 *)(extraout_RAX + 8);
    format.len = 0x12;
    format.str = "local identity: %w";
    a.len = 1;
    a.array = (any *)local_b8;
    a.cap = 1;
    eVar18 = fmt::fmt_errorf(format,a);
    if (eVar18.tab == (error_itab *)0x0) {
      peVar4 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
      (peVar4->s).len = 0x12;
      (peVar4->s).str = "local identity: %w";
      eVar18.data = peVar4;
      eVar18.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
    }
    auVar2._16_8_ = 0;
    auVar2._0_8_ = eVar18.tab;
    auVar2._8_8_ = eVar18.data;
    return auVar2 << 0x40;
  }
  _Var19 = runtime::runtime_stringtoslicebyte(&local_1c0,self.PeerCertificate);
  mVar21 = encoding/pem::encoding_pem_Decode(_Var19);
  peVar5 = mVar21.~r0;
  if (((((peVar5 == (encoding_pem_Block *)0x0) || ((peVar5->Type).len != 0xb)) ||
       (piVar1 = (int *)(peVar5->Type).str, *piVar1 != 0x4349464954524543)) ||
      (((short)piVar1[1] != 0x5441 || (*(char *)((int)piVar1 + 10) != 'E')))) ||
     (mVar21.~r1.len != 0)) {
    peVar4 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar4->s).len = 0x1d;
    (peVar4->s).str = &DAT_00828d10;
    auVar11._0_16_ = ZEXT816(0x83d800) << 0x40;
    auVar11._16_8_ = peVar4;
    return auVar11;
  }
  _Var19.array = (peVar5->Bytes).array;
  _Var19.len = (peVar5->Bytes).len;
  _Var19.cap = (peVar5->Bytes).cap;
  mVar20 = crypto/x509::crypto_x509_ParseCertificate(_Var19);
  local_138 = mVar20.~r0;
  if (mVar20.~r1.tab != (error_itab *)0x0) {
    auVar3._16_8_ = 0;
    auVar3._0_8_ = mVar20.~r1.tab;
    auVar3._8_8_ = mVar20.~r1.data;
    return auVar3 << 0x40;
  }
  mVar22 = encoding/hex::encoding_hex_DecodeString(self.PeerSHA256);
  local_160 = mVar22.~r0.cap;
  local_140 = mVar22.~r0.array;
  if ((mVar22.~r1.tab != (error_itab *)0x0) || (mVar22.~r0.len != 0x20)) {
    peVar4 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar4->s).len = 0x18;
    (peVar4->s).str = &DAT_00826842;
    auVar10._0_16_ = ZEXT816(0x83d800) << 0x40;
    auVar10._16_8_ = peVar4;
    return auVar10;
  }
  data.array = (local_138->Raw).array;
  data.len = (local_138->Raw).len;
  data.cap = (local_138->Raw).cap;
  _local_288 = crypto/sha256::crypto_sha256_Sum256(data);
  local_1e0 = local_288._0_8_;
  uStack_1d8 = local_288._8_8_;
  local_1d0 = local_278;
  uStack_1c8 = pcStack_270;
  bVar15 = 0;
  for (iVar6 = 0; iVar6 < 0x20; iVar6 = iVar6 + 1) {
    bVar15 = bVar15 | local_140[iVar6] ^ local_208[iVar6 + 0x28];
  }
  if (bVar15 != 0) {
    peVar4 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar4->s).len = 0x25;
    (peVar4->s).str = &DAT_0082cee1;
    auVar14._0_16_ = ZEXT816(0x83d800) << 0x40;
    auVar14._16_8_ = peVar4;
    return auVar14;
  }
  if (local_138->IsCA == false) {
    peVar4 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar4->s).len = 0x2f;
    (peVar4->s).str = &DAT_008310b6;
    auVar13._0_16_ = ZEXT816(0x83d800) << 0x40;
    auVar13._16_8_ = peVar4;
    return auVar13;
  }
  iVar6 = crypto/x509::crypto_x509___Certificate__CheckSignatureFrom(local_138);
  if (iVar6 == 0) {
    local_18 = runtime::runtime_makemap_small();
    local_20 = runtime::runtime_makemap_small();
    local_148 = runtime::runtime_newobject(&crypto/x509::crypto_x509_CertPool___Struct_type.Type);
    local_148->byName = local_18;
    local_148->haveSum = local_20;
    crypto/x509::crypto_x509___CertPool__AddCert(local_148);
    local_28 = runtime::runtime_newobject(&github.com/pion/dtls/v3::dtls_Config___Struct_type.Type);
    pcVar7 = *runtime::runtime_newobject(&crypto/tls::_1_crypto_tls_Certificate___Array_type.Type);
    (pcVar7->Certificate).array = local_130;
    (pcVar7->Certificate).len = iStack_128;
    (pcVar7->Certificate).cap = local_120;
    (pcVar7->PrivateKey).tab = pcStack_118;
    (pcVar7->PrivateKey).data = local_110;
    (pcVar7->SupportedSignatureAlgorithms).array = pcStack_108;
    (pcVar7->SupportedSignatureAlgorithms).len = local_100;
    (pcVar7->SupportedSignatureAlgorithms).cap = iStack_f8;
    (pcVar7->OCSPStaple).array = local_f0;
    (pcVar7->OCSPStaple).len = iStack_e8;
    (pcVar7->OCSPStaple).cap = local_e0;
    (pcVar7->SignedCertificateTimestamps).array = p_Stack_d8;
    (pcVar7->SignedCertificateTimestamps).len = local_d0;
    (pcVar7->SignedCertificateTimestamps).cap = iStack_c8;
    (pcVar7->SignedCertificateTimestamps).cap = iStack_c8;
    pcVar7->Leaf = pcStack_c0;
    (local_28->Certificates).len = 1;
    (local_28->Certificates).cap = 1;
    (local_28->Certificates).array = pcVar7;
    local_28->RootCAs = local_148;
    local_28->ClientCAs = local_148;
    (local_28->ServerName).len = 0xc;
    (local_28->ServerName).str = &DAT_008218a4;
    local_28->ClientAuth = 4;
    pagVar8 = runtime::runtime_newobject
                        (&github.com/pion/dtls/v3/internal/ciphersuite::
                          _1_github_com_pion_dtls_v3_internal_ciphersuite_ID___Array_type.Type);
    (*pagVar8)[0] = 0xc02b;
    (local_28->CipherSuites).len = 1;
    (local_28->CipherSuites).cap = 1;
    (local_28->CipherSuites).array = *pagVar8;
    local_28->ExtendedMasterSecret = 1;
    local_28->ReplayProtectionWindow = 0x1000;
    local_28->MTU = 0x4b0;
    local_28->FlightInterval = 500000000;
    psVar9 = runtime::runtime_newobject(&struct___F_uintptr__X0___uint8_____Struct_type.Type);
    psVar9->F = (uintptr)pxcloud_next_internal_tunnel_Config_DTLSConfig_func1;
    (psVar9->X0).len = 0x20;
    (psVar9->X0).cap = local_160;
    (psVar9->X0).array = local_140;
    local_28->VerifyPeerCertificate = (func_____uint8_______x509_Certificate__error *)psVar9;
    return ZEXT824(local_28);
  }
  peVar4 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
  (peVar4->s).len = 0x24;
  (peVar4->s).str = &DAT_0082c5df;
  auVar12._0_16_ = ZEXT816(0x83d800) << 0x40;
  auVar12._16_8_ = peVar4;
  return auVar12;
}

