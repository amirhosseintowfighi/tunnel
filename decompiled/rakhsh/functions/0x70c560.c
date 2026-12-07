// rea decompile_all
// name: pxcloud-next/internal/carrier::pxcloud-next/internal/carrier.parseIPv4
// address: 0x70c560
// body: available
// range: 0x70c560-0x70c82b inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a61fc8 "Flags: []"}
   Golang source: pxcloud-next/internal/carrier/codec.go:60
   Golang stacktrace signature: func pxcloud-next/internal/carrier.parseIPv4() ??? */

undefined8
pxcloud-next/internal/carrier::pxcloud_next_internal_carrier_parseIPv4
          (undefined8 param_1,undefined8 param_2,undefined8 param_3,undefined8 param_4,
          undefined8 param_5,undefined8 param_6,undefined2 param_7,undefined2 param_8,
          undefined8 param_9,ushort *param_10,uint param_11,int param_12)

{
  undefined8 uVar1;
  dword dVar2;
  uint uVar3;
  undefined8 uStack0000000000000020;
  undefined8 uStack0000000000000028;
  undefined8 uStack0000000000000030;
  undefined8 uStack0000000000000038;
  undefined8 uStack0000000000000040;
  undefined8 uStack0000000000000048;
  undefined2 uStack0000000000000050;
  undefined2 uStack0000000000000052;
  undefined8 local_10;
  
  uStack0000000000000020 = param_1;
  uStack0000000000000030 = param_3;
  uStack0000000000000028 = param_2;
  uStack0000000000000040 = param_5;
  uStack0000000000000038 = param_4;
  uStack0000000000000048 = param_6;
  uStack0000000000000050 = param_7;
  uStack0000000000000052 = param_8;
  while( true ) {
    if (CURRENT_G.stackguard0 < &local_10) break;
    runtime::runtime_morestack_noctxt();
  }
  if (0x13 < (int)param_11) {
    if ((byte)((byte)*param_10 >> 4) == 4) {
      uVar3 = (uint)((byte)*param_10 & 0xf) * 4;
      if ((uVar3 < 0x14) || ((int)param_11 < (int)(uVar3 + 0x14))) {
        return 0;
      }
      if ((param_11 != (ushort)(param_10[1] << 8 | param_10[1] >> 8)) ||
         (*(byte *)((int)param_10 + 9) != 6)) {
        return 0;
      }
      if ((param_10[3] & 0xbf) == 0 && param_10[3] >> 8 == 0) {
        dVar2 = 0;
        for (; 1 < (int)uVar3; uVar3 = uVar3 - 2) {
          param_12 = param_12 + -2;
          dVar2 = dVar2 + (ushort)(*param_10 << 8 | *param_10 >> 8);
          param_10 = (ushort *)((int)param_10 + (uint)((dword)(-param_12 >> 0x3f) & 2));
        }
        if (uVar3 == 1) {
          dVar2 = dVar2 + (dword)(byte)*param_10 * 0x100;
        }
        for (; dVar2 >> 0x10 != 0; dVar2 = (dVar2 >> 0x10) + (dVar2 & 0xffff)) {
        }
        if ((short)dVar2 == -1) {
          local_10 = uStack0000000000000040;
          uVar1 = pxcloud_next_internal_carrier_parseSegment
                            (uStack0000000000000020,uStack0000000000000028,uStack0000000000000030,
                             uStack0000000000000038,uStack0000000000000040);
          return uVar1;
        }
      }
      return 0;
    }
  }
  return 0;
}

