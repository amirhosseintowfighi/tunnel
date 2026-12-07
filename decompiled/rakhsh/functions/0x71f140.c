// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.Run.func2
// address: 0x71f140
// body: available
// range: 0x71f140-0x71f20d inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a64e60 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:604
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.Run.func2() ???
   Golang signature [params_missing, return_info_missing, closure]: func(.context, ???) ??? */

void pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_Run_func2(_closure *_context)

{
  undefined8 uVar1;
  undefined8 *puVar2;
  _closureF *p_Var3;
  undefined8 *puVar4;
  _closureF *p_Var5;
  sdword sVar6;
  interface___ iVar7;
  undefined8 local_108 [16];
  undefined1 local_88 [112];
  pxcloud_next_internal_tunnel_Stats *local_18;
  _closureF *local_10;
  
  while (local_88 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack();
  }
  local_10 = _context[2].F;
  local_18 = (pxcloud_next_internal_tunnel_Stats *)_context[1].F;
  iVar7.data = &gostr_stopped;
  iVar7.tab = (interface____itab *)&string___String_type;
  sync/atomic::sync_atomic___Value__Store(&local_18->Phase,iVar7);
  sVar6 = 3;
  puVar2 = local_108;
  p_Var3 = local_10;
  do {
    p_Var5 = p_Var3;
    puVar4 = puVar2;
    uVar1 = *(undefined8 *)(p_Var5 + 8);
    *puVar4 = *(undefined8 *)p_Var5;
    puVar4[1] = uVar1;
    uVar1 = *(undefined8 *)(p_Var5 + 0x18);
    puVar4[2] = *(undefined8 *)(p_Var5 + 0x10);
    puVar4[3] = uVar1;
    uVar1 = *(undefined8 *)(p_Var5 + 0x28);
    puVar4[4] = *(undefined8 *)(p_Var5 + 0x20);
    puVar4[5] = uVar1;
    uVar1 = *(undefined8 *)(p_Var5 + 0x38);
    puVar4[6] = *(undefined8 *)(p_Var5 + 0x30);
    puVar4[7] = uVar1;
    sVar6 = sVar6 + -1;
    puVar2 = puVar4 + 8;
    p_Var3 = p_Var5 + 0x40;
  } while (sVar6 != 0);
  uVar1 = *(undefined8 *)(p_Var5 + 0x48);
  puVar4[8] = *(undefined8 *)(p_Var5 + 0x40);
  puVar4[9] = uVar1;
  uVar1 = *(undefined8 *)(p_Var5 + 0x58);
  puVar4[10] = *(undefined8 *)(p_Var5 + 0x50);
  puVar4[0xb] = uVar1;
  uVar1 = *(undefined8 *)(p_Var5 + 0x60);
  puVar4[0xb] = *(undefined8 *)(p_Var5 + 0x58);
  puVar4[0xc] = uVar1;
  pxcloud_next_internal_tunnel___Stats__WriteStatus(local_18);
  return;
}

