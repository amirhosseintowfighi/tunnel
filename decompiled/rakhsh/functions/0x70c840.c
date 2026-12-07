// rea decompile_all
// name: pxcloud-next/internal/carrier::pxcloud-next/internal/carrier.tcpChecksum
// address: 0x70c840
// body: available
// range: 0x70c840-0x70c9d3 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a62018 "Flags: []"}
   Golang source: pxcloud-next/internal/carrier/codec.go:77
   Golang stacktrace signature: func pxcloud-next/internal/carrier.tcpChecksum(struct? {8, 8, 8},
   struct? {8, 8, 8}, struct? {8, 8, 8}) ??? */

dword pxcloud-next/internal/carrier::pxcloud_next_internal_carrier_tcpChecksum
                (ushort *param_1,int param_2,uint param_3,ushort *param_4,int param_5,uint param_6,
                ushort *param_7,int param_8,int param_9)

{
  ushort *puVar1;
  dword dVar2;
  uint extraout_RCX;
  int unaff_RDX;
  ushort *extraout_RDI;
  uint extraout_R8;
  ushort *extraout_R9;
  int extraout_R10;
  int extraout_R11;
  ushort *puStack0000000000000008;
  ushort *puStack0000000000000020;
  ushort *puStack0000000000000038;
  
  puVar1 = param_1;
  if (param_2 != 4) {
    if (param_2 == 0x10) {
      for (unaff_RDX = 0; unaff_RDX < 10; unaff_RDX = unaff_RDX + 1) {
        if (*(char *)((int)param_1 + unaff_RDX) != '\0') goto LAB_0070c866;
      }
      if (((char)param_1[5] == -1) && (*(char *)((int)param_1 + 0xb) == -1)) {
        param_3 = param_3 - 0xc;
        puVar1 = param_1 + 6;
        goto LAB_0070c86a;
      }
    }
LAB_0070c866:
    param_3 = 0;
    puVar1 = (ushort *)0x0;
  }
LAB_0070c86a:
  puStack0000000000000008 = param_1;
  puStack0000000000000020 = param_4;
  puStack0000000000000038 = param_7;
  if (param_5 == 4) goto LAB_0070c882;
  if (param_5 != 0x10) goto LAB_0070c87d;
  unaff_RDX = 0;
  do {
    if (unaff_RDX < 10) {
      if (*(char *)((int)param_4 + unaff_RDX) != '\0') {
LAB_0070c87d:
        param_6 = 0;
        param_4 = (ushort *)0x0;
        goto LAB_0070c882;
      }
    }
    else {
      if (((char)param_4[5] != -1) || (*(char *)((int)param_4 + 0xb) != -1)) goto LAB_0070c87d;
      param_4 = param_4 + 6;
      param_6 = param_6 - 0xc;
LAB_0070c882:
      if (((puVar1 == (ushort *)0x0) || (param_4 == (ushort *)0x0)) || (0xffff < param_8)) {
        return 1;
      }
      if (1 < param_3) {
        if (3 < param_3) {
          if (1 < param_6) {
            if (3 < param_6) {
              dVar2 = (sdword)param_8 +
                      (dword)(ushort)(*puVar1 << 8 | *puVar1 >> 8) +
                      (dword)(ushort)(puVar1[1] << 8 | puVar1[1] >> 8) +
                      (dword)(ushort)(*param_4 << 8 | *param_4 >> 8) +
                      (dword)(ushort)(param_4[1] << 8 | param_4[1] >> 8) + 6;
              for (; 1 < param_8; param_8 = param_8 + -2) {
                param_9 = param_9 + -2;
                dVar2 = dVar2 + (ushort)(*param_7 << 8 | *param_7 >> 8);
                param_7 = (ushort *)((int)param_7 + (uint)((dword)(-param_9 >> 0x3f) & 2));
              }
              if (param_8 == 1) {
                dVar2 = dVar2 + (dword)(byte)*param_7 * 0x100;
              }
              for (; dVar2 >> 0x10 != 0; dVar2 = (dVar2 >> 0x10) + (dVar2 & 0xffff)) {
              }
              return ~dVar2;
            }
            runtime::runtime_panicBounds();
          }
          runtime::runtime_panicBounds();
        }
        runtime::runtime_panicBounds();
      }
      puVar1 = (ushort *)runtime::runtime_panicBounds();
      param_3 = extraout_RCX;
      param_4 = extraout_RDI;
      param_6 = extraout_R8;
      param_7 = extraout_R9;
      param_8 = extraout_R10;
      param_9 = extraout_R11;
    }
    unaff_RDX = unaff_RDX + 1;
  } while( true );
}

