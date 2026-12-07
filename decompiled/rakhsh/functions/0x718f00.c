// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.Handshake
// address: 0x718f00
// body: available
// range: 0x718f00-0x719124 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a64100 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:120
   Golang stacktrace signature: [partial] func pxcloud-next/internal/tunnel.Handshake(struct? {8,
   ???}) ??? */

undefined1  [24]
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_Handshake
          (context_Context_itab *param_1,unsafe_Pointer param_2,undefined8 param_3,
          undefined8 param_4,undefined8 param_5,undefined8 param_6)

{
  undefined1 auVar1 [24];
  undefined1 auVar2 [24];
  undefined1 auVar3 [24];
  context_Context cVar4;
  undefined8 *puVar5;
  undefined8 *puVar6;
  undefined8 *puVar7;
  undefined8 extraout_RAX;
  dtls_Conn *extraout_RAX_00;
  dtls_Conn *extraout_RAX_01;
  dtls_Conn *self;
  undefined8 *puVar8;
  undefined8 extraout_RCX;
  undefined8 extraout_RCX_00;
  undefined8 extraout_RCX_01;
  undefined8 uVar9;
  sdword sVar10;
  int extraout_RBX;
  int extraout_RBX_00;
  int extraout_RBX_01;
  int iVar11;
  error eVar12;
  undefined8 uStack0000000000000008;
  int in_stack_00000010;
  context_Context_itab *pcStack00000000000000f0;
  unsafe_Pointer pvStack00000000000000f8;
  undefined8 uStack0000000000000100;
  undefined8 uStack0000000000000108;
  undefined8 uStack0000000000000110;
  undefined8 uStack0000000000000118;
  undefined8 auStackY_508 [128];
  pxcloud_next_internal_tunnel_Config in_stack_fffffffffffffef8;
  undefined1 auStack_1e [22];
  
  pcStack00000000000000f0 = param_1;
  uStack0000000000000100 = param_3;
  pvStack00000000000000f8 = param_2;
  uStack0000000000000110 = param_5;
  uStack0000000000000108 = param_4;
  uStack0000000000000118 = param_6;
  while (auStack_1e + -0x6a <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  sVar10 = 3;
  puVar5 = auStackY_508 + 0x80;
  puVar6 = &uStack0000000000000008;
  do {
    puVar8 = puVar6;
    puVar7 = puVar5;
    uVar9 = puVar8[1];
    *puVar7 = *puVar8;
    puVar7[1] = uVar9;
    uVar9 = puVar8[3];
    puVar7[2] = puVar8[2];
    puVar7[3] = uVar9;
    uVar9 = puVar8[5];
    puVar7[4] = puVar8[4];
    puVar7[5] = uVar9;
    uVar9 = puVar8[7];
    puVar7[6] = puVar8[6];
    puVar7[7] = uVar9;
    sVar10 = sVar10 + -1;
    puVar5 = puVar7 + 8;
    puVar6 = puVar8 + 8;
  } while (sVar10 != 0);
  uVar9 = puVar8[9];
  puVar7[8] = puVar8[8];
  puVar7[9] = uVar9;
  uVar9 = puVar8[0xb];
  puVar7[10] = puVar8[10];
  puVar7[0xb] = uVar9;
  uVar9 = puVar8[0xc];
  puVar7[0xb] = puVar8[0xb];
  puVar7[0xc] = uVar9;
  pxcloud_next_internal_tunnel_Config_DTLSConfig(in_stack_fffffffffffffef8);
  if (extraout_RBX != 0) {
    auVar3._8_8_ = extraout_RCX;
    auVar3._0_8_ = extraout_RBX;
    auVar3._16_8_ = 0;
    return auVar3 << 0x40;
  }
  if (((in_stack_00000010 == 6) && (*uStack0000000000000008 == 0x76726573)) &&
     ((short)uStack0000000000000008[1] == 0x7265)) {
    github.com/pion/dtls/v3::github_com_pion_dtls_v3_Server
              (uStack0000000000000100,uStack0000000000000108,uStack0000000000000110,
               uStack0000000000000118,extraout_RAX);
    self = extraout_RAX_00;
    uVar9 = extraout_RCX_00;
    iVar11 = extraout_RBX_00;
  }
  else {
    github.com/pion/dtls/v3::github_com_pion_dtls_v3_Client
              (uStack0000000000000100,uStack0000000000000108,uStack0000000000000110,
               uStack0000000000000118,extraout_RAX);
    self = extraout_RAX_01;
    uVar9 = extraout_RCX_01;
    iVar11 = extraout_RBX_01;
  }
  if (iVar11 != 0) {
    auVar2._8_8_ = uVar9;
    auVar2._0_8_ = iVar11;
    auVar2._16_8_ = 0;
    return auVar2 << 0x40;
  }
  cVar4.data = pvStack00000000000000f8;
  cVar4.tab = pcStack00000000000000f0;
  eVar12 = github.com/pion/dtls/v3::github_com_pion_dtls_v3___Conn__HandshakeContext(self,cVar4);
  if (eVar12.tab == (error_itab *)0x0) {
    return ZEXT824(self);
  }
  github.com/pion/dtls/v3::github_com_pion_dtls_v3___Conn__Close(self);
  auVar1._16_8_ = 0;
  auVar1._0_8_ = eVar12.tab;
  auVar1._8_8_ = eVar12.data;
  return auVar1 << 0x40;
}

