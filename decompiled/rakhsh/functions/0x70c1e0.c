// rea decompile_all
// name: pxcloud-next/internal/carrier::pxcloud-next/internal/carrier.parseSegment
// address: 0x70c1e0
// body: available
// range: 0x70c1e0-0x70c559 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a61f78 "Flags: []"}
   Golang source: pxcloud-next/internal/carrier/codec.go:36
   Golang stacktrace signature: func pxcloud-next/internal/carrier.parseSegment() ??? */

undefined1  [40]
pxcloud-next/internal/carrier::pxcloud_next_internal_carrier_parseSegment
          (undefined8 param_1,undefined8 param_2,undefined8 param_3,undefined8 param_4,
          undefined8 param_5,undefined8 param_6,ushort param_7,ushort param_8,undefined8 param_9,
          int param_10,int param_11,int param_12,int param_13,int param_14,int param_15,
          ushort *param_16,int param_17,int param_18)

{
  net_IP self;
  net_IP self_00;
  char cVar1;
  short sVar2;
  int iVar8;
  undefined1 auVar3 [40];
  undefined1 auVar4 [40];
  undefined1 auVar5 [40];
  undefined1 auVar6 [40];
  undefined1 auVar7 [40];
  undefined8 uVar9;
  undefined8 uVar10;
  undefined1 uStack0000000000000000;
  undefined8 uStack0000000000000050;
  undefined8 uStack0000000000000058;
  undefined8 uStack0000000000000060;
  undefined8 uStack0000000000000068;
  undefined8 uStack0000000000000070;
  undefined8 uStack0000000000000078;
  ushort uStack0000000000000080;
  ushort uStack0000000000000082;
  
  uStack0000000000000050 = param_1;
  uStack0000000000000060 = param_3;
  uStack0000000000000058 = param_2;
  uStack0000000000000070 = param_5;
  uStack0000000000000068 = param_4;
  uStack0000000000000078 = param_6;
  uStack0000000000000080 = param_7;
  uStack0000000000000082 = param_8;
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  self.len = param_11;
  self.array = (uint8 *)param_10;
  self.cap = param_12;
  cVar1 = net::net_IP_Equal(self);
  if ((cVar1 == '\0') ||
     (self_00.len = param_14, self_00.array = (uint8 *)param_13, self_00.cap = param_15,
     cVar1 = net::net_IP_Equal(self_00), cVar1 == '\0')) {
    auVar6._0_24_ = ZEXT824(0);
    auVar6._24_8_ = PTR__errors_errorString__implements__error__itab_00b266b0;
    auVar6._32_8_ = PTR_gostr_raw_TCP_carrier_destination_does_00b266b8;
    return auVar6;
  }
  if (0x578 < param_17 - 0x14U) {
    auVar5._0_24_ = ZEXT824(0);
    auVar5._24_8_ = PTR__errors_errorString__implements__error__itab_00b266d0;
    auVar5._32_8_ = PTR_gostr_invalid_raw_TCP_carrier_packet_00b266d8;
    return auVar5;
  }
  if ((uStack0000000000000082 != (ushort)(*param_16 << 8 | *param_16 >> 8)) ||
     (uStack0000000000000080 != (ushort)(param_16[1] << 8 | param_16[1] >> 8))) {
    auVar4._0_24_ = ZEXT824(0);
    auVar4._24_8_ = PTR__errors_errorString__implements__error__itab_00b266b0;
    auVar4._32_8_ = PTR_gostr_raw_TCP_carrier_destination_does_00b266b8;
    return auVar4;
  }
  if ((((char)param_16[6] != 'P') || (*(char *)((int)param_16 + 0xd) != '\x18')) ||
     ((param_16[9] & 0xff) != 0 || param_16[9] >> 8 != 0)) {
    auVar3._0_24_ = ZEXT824(0);
    auVar3._24_8_ = PTR__errors_errorString__implements__error__itab_00b266d0;
    auVar3._32_8_ = PTR_gostr_invalid_raw_TCP_carrier_packet_00b266d8;
    return auVar3;
  }
  if (param_11 == 4) {
    uVar9 = 4;
  }
  else {
    if (param_11 == 0x10) {
      for (iVar8 = 0; iVar8 < 10; iVar8 = iVar8 + 1) {
        if (*(char *)(param_10 + iVar8) != '\0') goto LAB_0070c3a4;
      }
      if ((*(char *)(param_10 + 10) == -1) && (*(char *)(param_10 + 0xb) == -1)) {
        param_10 = param_10 + 0xc;
        param_12 = param_12 + -0xc;
        uVar9 = 4;
        goto LAB_0070c3ab;
      }
    }
LAB_0070c3a4:
    uVar9 = 0;
    param_12 = 0;
    param_10 = 0;
  }
LAB_0070c3ab:
  if (param_14 == 4) {
    uVar10 = 4;
  }
  else {
    if (param_14 == 0x10) {
      for (iVar8 = 0; iVar8 < 10; iVar8 = iVar8 + 1) {
        if (*(char *)(iVar8 + param_13) != '\0') goto LAB_0070c45a;
      }
      if ((*(char *)(param_13 + 10) == -1) && (*(char *)(param_13 + 0xb) == -1)) {
        param_15 = param_15 + -0xc;
        param_13 = param_13 + 0xc;
        uVar10 = 4;
        goto LAB_0070c3e4;
      }
    }
LAB_0070c45a:
    param_15 = 0;
    uVar10 = 0;
    param_13 = 0;
  }
LAB_0070c3e4:
  sVar2 = pxcloud_next_internal_carrier_tcpChecksum
                    (param_10,uVar9,param_12,param_13,uVar10,param_15,param_16,param_17,param_18);
  if (sVar2 == 0) {
    return ZEXT2440(CONCAT816(param_18 + -0x14,
                              CONCAT88(param_17 - 0x14U,
                                       (int)param_16 +
                                       (uint)((dword)(-(param_18 + -0x14) >> 0x3f) & 0x14))));
  }
  auVar7._0_24_ = ZEXT824(0);
  auVar7._24_8_ = PTR__errors_errorString__implements__error__itab_00b266d0;
  auVar7._32_8_ = PTR_gostr_invalid_raw_TCP_carrier_packet_00b266d8;
  return auVar7;
}

