// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.newReceiveQueue
// address: 0x7165a0
// body: available
// range: 0x7165a0-0x7168b1 inclusive
// range: 0x7168b3-0x7168d1 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Ghidra Listing reports a terminal call at 0x7168ad to 0x44a020 runtime::runtime.panicdivide (external=false, thunk=false, hasNoReturn=true); fallthrough is excluded by Ghidra's flow model. This records Ghidra's FunctionManager flag, not an independent verification that the callee cannot return.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x00716810) */
/* WARNING: Removing unreachable block (ram,0x0071675a) */
/* WARNING: Removing unreachable block (ram,0x00716614) */
/* WARNING: Removing unreachable block (ram,0x00716669) */
/* WARNING: Removing unreachable block (ram,0x007167aa) */
/* WARNING: Removing unreachable block (ram,0x00716874) */
/* Golang function info: {@address 00a63cf0 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/receive.go:18
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.newReceiveQueue() ??? */

pxcloud_next_internal_tunnel_receiveQueue *
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_newReceiveQueue
          (pxcloud_next_internal_tunnel_Stats *param_1)

{
  undefined8 uVar1;
  undefined8 *puVar2;
  undefined8 *puVar3;
  pxcloud_next_internal_tunnel_receiveQueue *ppVar4;
  runtime_hchan *prVar5;
  int size;
  struct___F_uintptr__X0__tunnel_receiveQueue__ *psVar6;
  undefined8 *puVar7;
  int iVar8;
  undefined8 *puVar9;
  sdword sVar10;
  undefined8 uStack0000000000000008;
  byte in_stack_000000c8;
  pxcloud_next_internal_tunnel_Stats *ppStack00000000000000f0;
  undefined8 local_f8 [10];
  undefined1 local_a8 [32];
  int local_88;
  int local_40;
  runtime_hchan *local_10;
  
  ppStack00000000000000f0 = param_1;
  while (local_a8 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  local_10 = runtime::runtime_makechan(&chan_tunnel_packet___Chan_type,0x100);
  ppVar4 = runtime::runtime_newobject(&pxcloud_next_internal_tunnel_receiveQueue___Struct_type.Type)
  ;
  ppVar4->legacy = (bool)(in_stack_000000c8 ^ 1);
  ppVar4->reliable = local_10;
  ppVar4->stats = ppStack00000000000000f0;
  if (in_stack_000000c8 != 0) {
    prVar5 = runtime::runtime_makechan(&chan_tunnel_packet___Chan_type,0x40);
    ppVar4->direct = prVar5;
    sVar10 = 3;
    puVar2 = local_f8;
    puVar3 = &uStack0000000000000008;
    do {
      puVar9 = puVar3;
      puVar7 = puVar2;
      uVar1 = puVar9[1];
      *puVar7 = *puVar9;
      puVar7[1] = uVar1;
      uVar1 = puVar9[3];
      puVar7[2] = puVar9[2];
      puVar7[3] = uVar1;
      uVar1 = puVar9[5];
      puVar7[4] = puVar9[4];
      puVar7[5] = uVar1;
      uVar1 = puVar9[7];
      puVar7[6] = puVar9[6];
      puVar7[7] = uVar1;
      sVar10 = sVar10 + -1;
      puVar2 = puVar7 + 8;
      puVar3 = puVar9 + 8;
    } while (sVar10 != 0);
    uVar1 = puVar9[9];
    puVar7[8] = puVar9[8];
    puVar7[9] = uVar1;
    uVar1 = puVar9[0xb];
    puVar7[10] = puVar9[10];
    puVar7[0xb] = uVar1;
    uVar1 = puVar9[0xc];
    puVar7[0xb] = puVar9[0xb];
    puVar7[0xc] = uVar1;
    iVar8 = (local_88 + 0x51) * 8000;
    if (iVar8 == 0) {
                    /* WARNING: Subroutine does not return */
      runtime::runtime_panicdivide();
    }
    if (iVar8 == -1) {
      size = local_40 * -50000000;
    }
    else {
      size = (local_40 * 50000000) / iVar8;
    }
    if (size < 1) {
      size = 1;
    }
    else if (0x400 < size) {
      size = 0x400;
    }
    prVar5 = runtime::runtime_makechan(&chan_tunnel_packet___Chan_type,size);
    ppVar4->bulk = prVar5;
  }
  runtime::runtime_chancap(ppVar4->reliable);
  psVar6 = runtime::runtime_newobject
                     (&struct___F_uintptr__X0__tunnel_receiveQueue_____Struct_type.Type);
  psVar6->F = (uintptr)pxcloud_next_internal_tunnel_newReceiveQueue_func1;
  psVar6->X0 = ppVar4;
  pxcloud_next_internal_tunnel___Stats__bindQueue(ppStack00000000000000f0);
  runtime::runtime_chancap(ppVar4->direct);
  psVar6 = runtime::runtime_newobject
                     (&struct___F_uintptr__X0__tunnel_receiveQueue_____Struct_type.Type);
  psVar6->F = (uintptr)pxcloud_next_internal_tunnel_newReceiveQueue_func2;
  psVar6->X0 = ppVar4;
  pxcloud_next_internal_tunnel___Stats__bindQueue(ppStack00000000000000f0);
  runtime::runtime_chancap(ppVar4->bulk);
  psVar6 = runtime::runtime_newobject
                     (&struct___F_uintptr__X0__tunnel_receiveQueue_____Struct_type.Type);
  psVar6->F = (uintptr)pxcloud_next_internal_tunnel_newReceiveQueue_func3;
  psVar6->X0 = ppVar4;
  pxcloud_next_internal_tunnel___Stats__bindQueue(ppStack00000000000000f0);
  return ppVar4;
}

