// rea decompile_all
// name: pxcloud-next/internal/carrier::pxcloud-next/internal/carrier.marshalSegment
// address: 0x70bfe0
// body: available
// range: 0x70bfe0-0x70c1d1 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a61f20 "Flags: []"}
   Golang source: pxcloud-next/internal/carrier/codec.go:18
   Golang stacktrace signature: func pxcloud-next/internal/carrier.marshalSegment() ??? */

ushort * pxcloud-next/internal/carrier::pxcloud_next_internal_carrier_marshalSegment
                   (undefined8 param_1,undefined8 param_2,undefined8 param_3,undefined8 param_4,
                   undefined8 param_5,undefined8 param_6,ushort param_7,ushort param_8,dword param_9
                   ,int param_10,int param_11,undefined8 param_12,dword param_13)

{
  ushort uVar1;
  ushort *puVar2;
  int len;
  int iVar3;
  __uint8 _Var4;
  undefined1 uStack0000000000000000;
  undefined8 uStack0000000000000028;
  undefined8 uStack0000000000000030;
  undefined8 uStack0000000000000038;
  undefined8 uStack0000000000000040;
  undefined8 uStack0000000000000048;
  undefined8 uStack0000000000000050;
  ushort uStack0000000000000058;
  ushort uStack000000000000005a;
  dword dStack0000000000000060;
  
  uStack0000000000000028 = param_1;
  uStack0000000000000038 = param_3;
  uStack0000000000000030 = param_2;
  uStack0000000000000048 = param_5;
  uStack0000000000000040 = param_4;
  uStack0000000000000050 = param_6;
  uStack0000000000000058 = param_7;
  uStack000000000000005a = param_8;
  dStack0000000000000060 = param_9;
  while( true ) {
    if (CURRENT_G.stackguard0 < &uStack0000000000000000) break;
    runtime::runtime_morestack_noctxt();
  }
  if (0x578 < param_11) {
    return (ushort *)0x0;
  }
  len = param_11 + 0x14;
  _Var4 = runtime::runtime_makeslice(&uint8___Uint8_type,len,len);
  puVar2 = (ushort *)_Var4.array;
  iVar3 = (uint)((dword)(-param_11 >> 0x3f) & 0x14) + (int)puVar2;
  *puVar2 = uStack0000000000000058 << 8 | uStack0000000000000058 >> 8;
  puVar2[1] = uStack000000000000005a << 8 | uStack000000000000005a >> 8;
  *(dword *)(puVar2 + 2) =
       dStack0000000000000060 >> 0x18 | (dStack0000000000000060 & 0xff0000) >> 8 |
       (dStack0000000000000060 & 0xff00) << 8 | dStack0000000000000060 << 0x18;
  *(dword *)(puVar2 + 4) =
       param_13 >> 0x18 | (param_13 & 0xff0000) >> 8 | (param_13 & 0xff00) << 8 | param_13 << 0x18;
  *(undefined1 *)(puVar2 + 6) = 0x50;
  *(undefined1 *)((int)puVar2 + 0xd) = 0x18;
  puVar2[7] = 0xffff;
  if (param_10 != iVar3) {
    runtime::runtime_memmove(iVar3);
  }
  uVar1 = pxcloud_next_internal_carrier_tcpChecksum
                    (uStack0000000000000028,uStack0000000000000030,uStack0000000000000038,
                     uStack0000000000000040,uStack0000000000000048,uStack0000000000000050,puVar2,len
                     ,len);
  puVar2[8] = uVar1 << 8 | uVar1 >> 8;
  return puVar2;
}

