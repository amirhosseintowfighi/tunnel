// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.classifyLane
// address: 0x7163e0
// body: available
// range: 0x7163e0-0x716586 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a63c98 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/packet.go:38
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.classifyLane(struct? {8, 8, 8},
   struct? {8, 8}, 1) ??? */

undefined1  [16]
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_classifyLane
          (byte *param_1,uint param_2,int param_3,sdword *param_4,int param_5,char param_6)

{
  byte bVar1;
  ushort uVar2;
  ushort uVar3;
  int iVar4;
  uint uVar5;
  uint uVar6;
  undefined1 auVar7 [16];
  undefined1 auVar8 [16];
  undefined1 auVar9 [16];
  undefined1 auVar10 [16];
  
  iVar4 = 0;
  while( true ) {
    if (((int)param_2 < 0x14) || (*param_1 >> 4 != 4)) {
      return ZEXT816(0);
    }
    uVar5 = (uint)(*param_1 & 0xf);
    uVar6 = uVar5 * 4;
    if ((uVar6 < 0x14) || ((int)param_2 < (int)uVar6)) {
      return ZEXT816(0);
    }
    if (param_2 != (ushort)(*(ushort *)(param_1 + 2) << 8 | *(ushort *)(param_1 + 2) >> 8)) {
      return ZEXT816(0);
    }
    param_3 = param_3 + uVar5 * -4;
    uVar6 = -param_3 >> 0x3f & uVar6;
    bVar1 = param_1[9];
    uVar2 = *(ushort *)(param_1 + 6) << 8;
    uVar3 = *(ushort *)(param_1 + 6) >> 8;
    param_2 = param_2 + uVar5 * -4;
    if (4 < bVar1) break;
    if (bVar1 == 1) {
      auVar7._8_8_ = 1;
      auVar7._0_8_ = 1;
      return auVar7;
    }
    if (bVar1 != 4) goto LAB_00716570;
    if ((uVar2 & 0x3fff) != 0 || uVar3 != 0) {
      return ZEXT816(1) << 0x40;
    }
    if (3 < iVar4) {
      return ZEXT816(0);
    }
    iVar4 = iVar4 + 1;
    param_1 = param_1 + uVar6;
  }
  if (bVar1 == 6) {
    if (param_6 == '\0') {
      return ZEXT816(1) << 0x40;
    }
    auVar8._8_8_ = 1;
    auVar8._0_8_ = 2;
    return auVar8;
  }
  if (bVar1 == 0x11) {
    if ((uVar2 & 0x3fff) != 0 || uVar3 != 0) {
      auVar10._8_8_ = 1;
      auVar10._0_8_ = 1;
      return auVar10;
    }
    if (((int)param_2 < 8) ||
       ((ushort)(*(ushort *)(param_1 + uVar6 + 4) << 8 | *(ushort *)(param_1 + uVar6 + 4) >> 8) !=
        param_2)) {
      return ZEXT816(0);
    }
    if ((((param_5 == 6) && ((*param_4 == 0x696d6167 && ((short)param_4[1] == 0x676e)))) ||
        ((ushort)(*(ushort *)(param_1 + uVar6) << 8 | *(ushort *)(param_1 + uVar6) >> 8) == 0xb3a6))
       || ((ushort)(*(ushort *)(param_1 + uVar6 + 2) << 8 | *(ushort *)(param_1 + uVar6 + 2) >> 8)
           == 0xb3a6)) {
      auVar9._8_8_ = 1;
      auVar9._0_8_ = 1;
      return auVar9;
    }
    return ZEXT816(1) << 0x40;
  }
LAB_00716570:
  return ZEXT816(1) << 0x40;
}

