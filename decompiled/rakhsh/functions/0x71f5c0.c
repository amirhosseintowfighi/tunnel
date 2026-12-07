// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.(*Stats).bindKCPTiming.func1
// address: 0x71f5c0
// body: available
// range: 0x71f5c0-0x71f72f inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x0071f699) */
/* WARNING: Removing unreachable block (ram,0x0071f635) */
/* WARNING: Removing unreachable block (ram,0x0071f702) */
/* Golang function info: {@address 00a650e8 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/telemetry.go:152
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.(*Stats).bindKCPTiming.func1() ???
   Golang signature [params_missing, return_info_missing, closure]: func(.context, ???) ???
   Golang method in type *Stats */

internal_runtime_maps_Map *
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel___Stats__bindKCPTiming_func1
          (struct___F_uintptr__X0__kcp_UDPSession__ *_context)

{
  kcp_UDPSession *self;
  uint32 uVar1;
  internal_runtime_maps_Map *m;
  unsafe_Pointer pvVar2;
  undefined8 *puVar3;
  string s;
  string s_00;
  string s_01;
  undefined1 uStack0000000000000000;
  
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack();
  }
  self = _context->X0;
  m = runtime::runtime_makemap_small();
  uVar1 = github.com/xtaci/kcp-go/v5::github_com_xtaci_kcp_go_v5___UDPSession__GetRTO(self);
  pvVar2 = runtime::runtime_convT32(uVar1);
  s.len = 6;
  s.str = "rto_ms";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,m,s);
  *puVar3 = &uint32___Uint32_type;
  puVar3[1] = pvVar2;
  uVar1 = github.com/xtaci/kcp-go/v5::github_com_xtaci_kcp_go_v5___UDPSession__GetSRTT(self);
  pvVar2 = runtime::runtime_convT32(uVar1);
  s_00.len = 7;
  s_00.str = "srtt_ms";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,m,s_00);
  *puVar3 = &int32___Int32_type;
  puVar3[1] = pvVar2;
  uVar1 = github.com/xtaci/kcp-go/v5::github_com_xtaci_kcp_go_v5___UDPSession__GetSRTTVar(self);
  pvVar2 = runtime::runtime_convT32(uVar1);
  s_01.len = 9;
  s_01.str = "rttvar_ms";
  puVar3 = runtime::runtime_mapassign_faststr(&map_string_interface______Map_type,m,s_01);
  *puVar3 = &int32___Int32_type;
  puVar3[1] = pvVar2;
  return m;
}

